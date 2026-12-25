// Package repository persists queue tickets in PostgreSQL. Every claim and
// transition is guarded by row locks plus a version predicate.
package repository

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
)

type Postgres struct{ DB *db.DB }

var _ queues.Repository = Postgres{}

const ticketColumns = `
	t.id, t.location_id, t.service_id, t.service_date::text, t.source, t.queue_sequence, t.prefix, t.queue_number, t.booking_code,
	t.status, coalesce(t.status_reason, ''), t.policy_snapshot,
	t.service_start_at, t.service_end_at, t.check_in_opens_at, t.check_in_deadline_at, t.deadline_revision, t.deadline_extended_at,
	t.booked_at, t.checked_in_at, coalesce(t.check_in_method, ''), t.called_at, t.last_called_at, t.serving_at, t.completed_at,
	t.skipped_at, t.cancelled_at, t.no_show_at, t.expired_at, t.terminal_at,
	t.call_cycle, t.calls_in_cycle, t.cycle_started_at, t.total_calls, t.capacity_released_at,
	coalesce(t.assigned_counter_id::text, ''), coalesce(t.counter_session_id::text, ''), coalesce(t.near_turn_threshold, 0), t.browser_alerts_enabled,
	t.public_token_expires_at, t.retention_due_at, t.version`

func ticketTargets(t *queues.Ticket, policy *[]byte) []any {
	return []any{
		&t.ID, &t.LocationID, &t.ServiceID, &t.ServiceDate, &t.Source, &t.Sequence, &t.Prefix, &t.Number, &t.BookingCode,
		&t.Status, &t.StatusReason, policy,
		&t.ServiceStartAt, &t.ServiceEndAt, &t.CheckInOpensAt, &t.CheckInDeadlineAt, &t.DeadlineRevision, &t.DeadlineExtendedAt,
		&t.BookedAt, &t.CheckedInAt, &t.CheckInMethod, &t.CalledAt, &t.LastCalledAt, &t.ServingAt, &t.CompletedAt,
		&t.SkippedAt, &t.CancelledAt, &t.NoShowAt, &t.ExpiredAt, &t.TerminalAt,
		&t.Cycle, &t.CallsInCycle, &t.CycleStartedAt, &t.TotalCalls, &t.CapacityReleasedAt,
		&t.CounterID, &t.SessionID, &t.NearTurn, &t.BrowserAlerts,
		&t.PublicExpiresAt, &t.RetentionDueAt, &t.Version,
	}
}

func scanTicket(row pgx.CollectableRow) (*queues.Ticket, error) {
	ticket, policy := &queues.Ticket{}, []byte{}
	if err := row.Scan(ticketTargets(ticket, &policy)...); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(policy, &ticket.Policy); err != nil {
		return nil, fmt.Errorf("decode policy snapshot: %w", err)
	}
	return ticket, nil
}

func (p Postgres) tickets(ctx context.Context, clause string, arguments ...any) ([]*queues.Ticket, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `SELECT `+ticketColumns+` FROM queue_tickets t `+clause, arguments...)
	return db.Collect(rows, err, scanTicket)
}

// LockIdentity serializes registrations of one phone at one location and date,
// which makes the cross-service duplicate rule race-free.
func (p Postgres) LockIdentity(ctx context.Context, locationID, date string, phoneDigest []byte) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, locationID+"|"+date+"|"+hex.EncodeToString(phoneDigest))
	return err
}

func (p Postgres) ActiveServicesOf(ctx context.Context, locationID, date string, phoneDigest []byte) ([]string, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT service_id::text FROM queue_tickets
		WHERE location_id = $1 AND service_date = $2::text::date AND customer_phone_digest = $3 AND terminal_at IS NULL`, locationID, date, phoneDigest)
	return db.Collect(rows, err, pgx.RowTo[string])
}

// LockDay takes the service-day row lock that protects capacity and numbering.
func (p Postgres) LockDay(ctx context.Context, locationID, serviceID, date string, now time.Time) error {
	if _, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO queue_sequences (service_id, location_id, service_date, updated_at) VALUES ($1, $2, $3::text::date, $4)
		ON CONFLICT (service_id, service_date) DO NOTHING`, serviceID, locationID, date, now); err != nil {
		return err
	}
	_, err := p.DB.Q(ctx).Exec(ctx, `SELECT last_value FROM queue_sequences WHERE service_id = $1 AND service_date = $2::text::date FOR UPDATE`, serviceID, date)
	return err
}

func (p Postgres) Consumed(ctx context.Context, serviceID, date string) (int, error) {
	var count int
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT count(*) FROM queue_tickets WHERE service_id = $1 AND service_date = $2::text::date AND capacity_released_at IS NULL`, serviceID, date).Scan(&count)
	return count, err
}

func (p Postgres) NextSequence(ctx context.Context, serviceID, date string, now time.Time) (int, error) {
	var value int
	err := p.DB.Q(ctx).QueryRow(ctx, `
		UPDATE queue_sequences SET last_value = last_value + 1, updated_at = $3 WHERE service_id = $1 AND service_date = $2::text::date RETURNING last_value`,
		serviceID, date, now).Scan(&value)
	return value, err
}

func (p Postgres) BookingCodeTaken(ctx context.Context, locationID, date, code string) (bool, error) {
	var taken bool
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM queue_tickets WHERE location_id = $1 AND service_date = $2::text::date AND booking_code = $3)`, locationID, date, code).Scan(&taken)
	return taken, err
}

func (p Postgres) Insert(ctx context.Context, d queues.Draft) error {
	t := d.Ticket
	policy, err := json.Marshal(t.Policy)
	if err != nil {
		return fmt.Errorf("encode policy snapshot: %w", err)
	}
	_, err = p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO queue_tickets (id, location_id, service_id, service_date, source, queue_sequence, prefix, queue_number, booking_code,
			public_token_digest, public_token_expires_at, customer_name_ct, customer_phone_ct, customer_phone_digest, customer_name_digests, additional_fields_ct,
			consent_version, consented_at, status, policy_version, policy_snapshot, service_start_at, service_end_at, check_in_opens_at, check_in_deadline_at,
			booked_at, capacity_consumed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4::text::date, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $18, $18, $18, $18)`,
		t.ID, t.LocationID, t.ServiceID, t.ServiceDate, string(t.Source), t.Sequence, t.Prefix, t.Number, t.BookingCode,
		d.TokenDigest, t.PublicExpiresAt, d.NameSealed, d.PhoneSealed, d.PhoneDigest, d.NameDigests, d.FieldsSealed,
		d.ConsentVersion, t.BookedAt, string(t.Status), t.Policy.Version, policy, t.ServiceStartAt, t.ServiceEndAt, t.CheckInOpensAt, t.CheckInDeadlineAt)
	if db.UniqueViolation(err) == "uq_active_phone_service_day" {
		return queues.ErrDuplicateTicket
	}
	return err
}

func (p Postgres) IDByToken(ctx context.Context, digest []byte, now time.Time) (string, error) {
	var id string
	err := p.DB.Q(ctx).QueryRow(ctx, `SELECT id::text FROM queue_tickets WHERE public_token_digest = $1 AND public_token_expires_at > $2`, digest, now).Scan(&id)
	if db.NoRows(err) {
		return "", queues.ErrTicketNotFound
	}
	return id, err
}

func (p Postgres) Lock(ctx context.Context, id string) (*queues.Ticket, error) {
	items, err := p.tickets(ctx, `WHERE t.id = $1 FOR UPDATE OF t`, id)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fault.ErrNotFound
	}
	return items[0], nil
}

// ClaimNext locks the FIFO winner. SKIP LOCKED lets another counter move on to
// the following ticket instead of waiting, so no ticket is claimed twice.
func (p Postgres) ClaimNext(ctx context.Context, locationID, date string, serviceIDs []string) (*queues.Ticket, error) {
	items, err := p.tickets(ctx, `
		WHERE t.location_id = $1 AND t.service_date = $2::text::date AND t.service_id = ANY ($3) AND t.status = 'CHECKED_IN'
		ORDER BY t.booked_at, t.queue_sequence, t.id LIMIT 1 FOR UPDATE OF t SKIP LOCKED`, locationID, date, serviceIDs)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return items[0], nil
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// Save persists the mutable state only when the row is unchanged since it was
// read, even if a caller forgot to lock it.
func (p Postgres) Save(ctx context.Context, t *queues.Ticket, previous queues.Status, now time.Time) error {
	tag, err := p.DB.Q(ctx).Exec(ctx, `
		UPDATE queue_tickets SET status = $4, status_reason = $5, check_in_deadline_at = $6, deadline_revision = $7, deadline_extended_at = $8,
			checked_in_at = $9, check_in_method = $10, called_at = $11, last_called_at = $12, serving_at = $13, completed_at = $14, skipped_at = $15,
			cancelled_at = $16, no_show_at = $17, expired_at = $18, terminal_at = $19, call_cycle = $20, calls_in_cycle = $21, cycle_started_at = $22,
			total_calls = $23, capacity_released_at = $24, assigned_counter_id = $25, counter_session_id = $26, public_token_expires_at = $27,
			retention_due_at = $28, version = version + 1, updated_at = $29
		WHERE id = $1 AND version = $2 AND status = $3`,
		t.ID, t.Version, string(previous), string(t.Status), nullable(t.StatusReason), t.CheckInDeadlineAt, t.DeadlineRevision, t.DeadlineExtendedAt,
		t.CheckedInAt, nullable(string(t.CheckInMethod)), t.CalledAt, t.LastCalledAt, t.ServingAt, t.CompletedAt, t.SkippedAt,
		t.CancelledAt, t.NoShowAt, t.ExpiredAt, t.TerminalAt, t.Cycle, t.CallsInCycle, t.CycleStartedAt,
		t.TotalCalls, t.CapacityReleasedAt, nullable(t.CounterID), nullable(t.SessionID), t.PublicExpiresAt, t.RetentionDueAt, now)
	if db.UniqueViolation(err) == "uq_active_ticket_per_counter" {
		return queues.ErrCounterBusy
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return queues.ErrStale
	}
	t.Version++
	return nil
}

func (p Postgres) SetNote(ctx context.Context, id string, sealed []byte) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE queue_tickets SET internal_note_ct = $2 WHERE id = $1`, id, sealed)
	return err
}

func (p Postgres) SetToken(ctx context.Context, id string, digest []byte, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE queue_tickets SET public_token_digest = $2, version = version + 1, updated_at = $3 WHERE id = $1`, id, digest, now)
	return err
}

func (p Postgres) SetEstimate(ctx context.Context, id string, callAt time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE queue_tickets SET estimated_call_at = $2 WHERE id = $1`, id, callAt)
	return err
}

func (p Postgres) SetNearTurn(ctx context.Context, id string, threshold int) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE queue_tickets SET near_turn_threshold = $2, version = version + 1 WHERE id = $1`, id, threshold)
	return err
}

func (p Postgres) SetBrowserAlerts(ctx context.Context, id string, enabled bool) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE queue_tickets SET browser_alerts_enabled = $2, version = version + 1 WHERE id = $1`, id, enabled)
	return err
}

func (p Postgres) AppendCall(ctx context.Context, t *queues.Ticket, session queues.Session, actorID string) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO queue_calls (id, ticket_id, call_number, call_cycle, counter_id, counter_session_id, actor_id, called_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, ids.New(), t.ID, t.TotalCalls, t.Cycle, session.CounterID, session.ID, actorID, t.LastCalledAt)
	return err
}

func (p Postgres) AppendEvent(ctx context.Context, e queues.Event) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO queue_events (id, ticket_id, event_type, previous_status, new_status, actor_type, actor_id, reason, counter_id, request_id, occurred_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		ids.New(), e.TicketID, string(e.Type), nullable(string(e.Previous)), string(e.Next), e.ActorType, nullable(e.ActorID), nullable(e.Reason), nullable(e.CounterID),
		reqctx.From(ctx).RequestID, e.At)
	return err
}

const selectRecord = `SELECT ` + ticketColumns + `,
		l.code, l.name, l.address, l.timezone, l.contact, l.arrival_instructions, s.name, s.code, s.requirements,
		coalesce(c.number, 0), coalesce(c.name, ''), coalesce(cs.officer_id::text, ''), coalesce(call.id::text, ''), coalesce(call.call_number, 0),
		t.customer_name_ct, t.customer_phone_ct, t.additional_fields_ct, t.internal_note_ct
	FROM queue_tickets t
	JOIN locations l ON l.id = t.location_id
	JOIN services s ON s.id = t.service_id
	LEFT JOIN counters c ON c.id = t.assigned_counter_id
	LEFT JOIN counter_sessions cs ON cs.id = t.counter_session_id
	LEFT JOIN LATERAL (SELECT id, call_number FROM queue_calls WHERE ticket_id = t.id ORDER BY call_number DESC LIMIT 1) call ON true `

func scanRecord(row pgx.CollectableRow) (queues.Record, error) {
	var r queues.Record
	var policy []byte
	targets := append(ticketTargets(&r.Ticket, &policy),
		&r.LocationCode, &r.LocationName, &r.Address, &r.Timezone, &r.Contact, &r.Arrival, &r.ServiceName, &r.ServiceCode, &r.Requirements,
		&r.CounterNumber, &r.CounterName, &r.OfficerID, &r.LastCallID, &r.LastCallNumber, &r.NameSealed, &r.PhoneSealed, &r.FieldsSealed, &r.NoteSealed)
	if err := row.Scan(targets...); err != nil {
		return r, err
	}
	if err := json.Unmarshal(policy, &r.Policy); err != nil {
		return r, fmt.Errorf("decode policy snapshot: %w", err)
	}
	return r, nil
}

func (p Postgres) records(ctx context.Context, clause string, arguments ...any) ([]queues.Record, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectRecord+clause, arguments...)
	return db.Collect(rows, err, scanRecord)
}

func (p Postgres) Record(ctx context.Context, id string) (queues.Record, error) {
	items, err := p.records(ctx, `WHERE t.id = $1`, id)
	if err != nil {
		return queues.Record{}, err
	}
	if len(items) == 0 {
		return queues.Record{}, fault.ErrNotFound
	}
	return items[0], nil
}

func (p Postgres) History(ctx context.Context, id string) ([]queues.History, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT e.event_type, coalesce(e.previous_status, ''), e.new_status, e.actor_type, coalesce(u.name, ''), coalesce(e.reason, ''), coalesce(c.number, 0), e.occurred_at
		FROM queue_events e LEFT JOIN users u ON u.id = e.actor_id LEFT JOIN counters c ON c.id = e.counter_id
		WHERE e.ticket_id = $1 ORDER BY e.occurred_at, e.id`, id)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (queues.History, error) {
		var h queues.History
		err := row.Scan(&h.Type, &h.Previous, &h.Next, &h.ActorType, &h.ActorName, &h.Reason, &h.Counter, &h.At)
		return h, err
	})
}

func (p Postgres) List(ctx context.Context, f queues.Filter) ([]queues.Record, error) {
	statuses := make([]string, len(f.Statuses))
	for index, status := range f.Statuses {
		statuses[index] = string(status)
	}
	var after any
	if f.AfterID != "" {
		after = f.AfterTime
	}
	return p.records(ctx, `
		WHERE t.location_id = $1 AND t.service_date = $2::text::date
			AND ($3::text = '' OR t.service_id = nullif($3::text, '')::uuid)
			AND (cardinality($4::text[]) = 0 OR t.status = ANY ($4))
			AND (NOT $5 OR t.queue_number = $6 OR t.booking_code = $7 OR t.customer_phone_digest = $8 OR $9::bytea = ANY (t.customer_name_digests))
			AND ($10::timestamptz IS NULL OR (t.booked_at, t.id) > ($10, nullif($11::text, '')::uuid))
		ORDER BY t.booked_at, t.id LIMIT $12`,
		f.LocationID, f.Date, f.ServiceID, statuses, f.Searching, f.Number, f.BookingCode, f.PhoneDigest, f.NameDigest, after, f.AfterID, f.Limit)
}

func (p Postgres) AtSession(ctx context.Context, sessionID string) ([]queues.Record, error) {
	return p.records(ctx, `WHERE t.counter_session_id = $1 AND t.status IN ('CALLED', 'SERVING')`, sessionID)
}

// Ahead counts tickets that would be called first. Once checked in, only other
// checked-in tickets can be called before this one.
func (p Postgres) Ahead(ctx context.Context, t *queues.Ticket) (int, error) {
	statuses := []string{string(queues.CheckedIn)}
	switch t.Status {
	case queues.CheckedIn:
	case queues.Booked:
		statuses = append(statuses, string(queues.Booked))
	default:
		return 0, nil
	}
	var count int
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT count(*) FROM queue_tickets
		WHERE service_id = $1 AND service_date = $2::text::date AND status = ANY ($3) AND (booked_at, queue_sequence, id) < ($4, $5, $6::text::uuid)`,
		t.ServiceID, t.ServiceDate, statuses, t.BookedAt, t.Sequence, t.ID).Scan(&count)
	return count, err
}

func (p Postgres) Loads(ctx context.Context, serviceIDs []string, date string, now time.Time) (map[string]queues.ServiceLoad, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT s.id::text, s.expected_duration_minutes, q.booked, q.checked_in, q.in_service, q.consumed, q.oldest, c.active, coalesce(m.median, 0), m.sample
		FROM services s
		CROSS JOIN LATERAL (
			SELECT count(*) FILTER (WHERE status = 'BOOKED') AS booked, count(*) FILTER (WHERE status = 'CHECKED_IN') AS checked_in,
				count(*) FILTER (WHERE status IN ('CALLED', 'SERVING')) AS in_service, count(*) FILTER (WHERE capacity_released_at IS NULL) AS consumed,
				min(checked_in_at) FILTER (WHERE status = 'CHECKED_IN') AS oldest
			FROM queue_tickets WHERE service_id = s.id AND service_date = $2::text::date) q
		CROSS JOIN LATERAL (
			SELECT count(*) AS active FROM counter_sessions cs JOIN counter_services link ON link.counter_id = cs.counter_id AND link.service_id = s.id
			WHERE cs.status = 'ACTIVE' AND (cs.service_id IS NULL OR cs.service_id = s.id)) c
		CROSS JOIN LATERAL (
			SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM completed_at - serving_at)) AS median, count(*) AS sample
			FROM (SELECT completed_at, serving_at FROM queue_tickets WHERE service_id = s.id AND status = 'COMPLETED' AND completed_at > $3
				ORDER BY completed_at DESC LIMIT $4) recent) m
		WHERE s.id = ANY ($1)`, serviceIDs, date, now.AddDate(0, 0, -queues.SampleDays), queues.SampleSize)
	if err != nil {
		return nil, err
	}
	output := make(map[string]queues.ServiceLoad, len(serviceIDs))
	var id string
	var expected int
	var median float64
	var load queues.ServiceLoad
	_, err = pgx.ForEachRow(rows, []any{&id, &expected, &load.Booked, &load.CheckedIn, &load.InService, &load.Consumed, &load.OldestWaitAt, &load.ActiveCounters, &median, &load.Sample}, func() error {
		load.Median = time.Duration(median * float64(time.Second))
		load.Duration = queues.EffectiveDuration(load.Median, load.Sample, time.Duration(expected)*time.Minute)
		output[id] = load
		load = queues.ServiceLoad{}
		return nil
	})
	return output, err
}

const selectCalled = `
	SELECT call.id::text, t.queue_number, t.service_id::text, s.name, c.number, c.name, t.status, call.call_number, call.called_at
	FROM queue_tickets t
	JOIN services s ON s.id = t.service_id
	JOIN LATERAL (SELECT id, call_number, counter_id, called_at FROM queue_calls WHERE ticket_id = t.id ORDER BY call_number DESC LIMIT 1) call ON true
	JOIN counters c ON c.id = coalesce(t.assigned_counter_id, call.counter_id) `

func scanCalled(row pgx.CollectableRow) (queues.CalledNumber, error) {
	var n queues.CalledNumber
	err := row.Scan(&n.CallID, &n.Number, &n.ServiceID, &n.ServiceName, &n.CounterNumber, &n.CounterName, &n.Status, &n.CallNumber, &n.At)
	return n, err
}

// CurrentNumbers lists the most recently called numbers of one service.
func (p Postgres) CurrentNumbers(ctx context.Context, serviceID, date string, limit int) ([]queues.CalledNumber, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectCalled+`
		WHERE t.service_id = $1 AND t.service_date = $2::text::date AND t.last_called_at IS NOT NULL
		ORDER BY (t.status IN ('CALLED', 'SERVING')) DESC, t.last_called_at DESC LIMIT $3`, serviceID, date, limit)
	return db.Collect(rows, err, scanCalled)
}

func (p Postgres) DisplayCalls(ctx context.Context, locationID, date string, limit int) (current, recent []queues.CalledNumber, err error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectCalled+`
		WHERE t.location_id = $1 AND t.service_date = $2::text::date AND t.status IN ('CALLED', 'SERVING') ORDER BY t.last_called_at DESC`, locationID, date)
	if current, err = db.Collect(rows, err, scanCalled); err != nil {
		return nil, nil, err
	}
	rows, err = p.DB.Q(ctx).Query(ctx, selectCalled+`
		WHERE t.location_id = $1 AND t.service_date = $2::text::date AND t.last_called_at IS NOT NULL AND t.status NOT IN ('CALLED', 'SERVING')
		ORDER BY t.last_called_at DESC LIMIT $3`, locationID, date, limit)
	recent, err = db.Collect(rows, err, scanCalled)
	return current, recent, err
}

func (p Postgres) Counts(ctx context.Context, locationID, date string) ([]queues.StatusCount, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT service_id::text, status, count(*) FROM queue_tickets WHERE location_id = $1 AND service_date = $2::text::date GROUP BY service_id, status`, locationID, date)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (queues.StatusCount, error) {
		var c queues.StatusCount
		err := row.Scan(&c.ServiceID, &c.Status, &c.Count)
		return c, err
	})
}

func (p Postgres) SessionSummary(ctx context.Context, sessionID string) (queues.SessionSummary, error) {
	var summary queues.SessionSummary
	var seconds float64
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT count(*), coalesce(avg(extract(epoch FROM completed_at - serving_at)), 0)::float8 FROM queue_tickets
		WHERE counter_session_id = $1 AND status = 'COMPLETED'`, sessionID).Scan(&summary.Completed, &seconds)
	summary.AverageDuration = time.Duration(seconds * float64(time.Second))
	return summary, err
}

func scanDue(row pgx.CollectableRow) (queues.Due, error) {
	var due queues.Due
	err := row.Scan(&due.TicketID, &due.ServiceID, &due.Date)
	return due, err
}

func (p Postgres) DeadlinesDue(ctx context.Context, now time.Time, limit int) ([]queues.Due, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT id::text, service_id::text, service_date::text FROM queue_tickets
		WHERE status = 'BOOKED' AND check_in_deadline_at <= $1 ORDER BY check_in_deadline_at, id LIMIT $2`, now, limit)
	return db.Collect(rows, err, scanDue)
}

func (p Postgres) RestoresDue(ctx context.Context, now time.Time, limit int) ([]queues.Due, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT id::text, service_id::text, service_date::text FROM queue_tickets
		WHERE status = 'SKIPPED' AND skipped_at + make_interval(secs => (policy_snapshot ->> 'restoreWindowSeconds')::int) <= $1
		ORDER BY skipped_at, id LIMIT $2`, now, limit)
	return db.Collect(rows, err, scanDue)
}

// PendingDays lists service days whose waiting customers still depend on a
// deadline that could move.
func (p Postgres) PendingDays(ctx context.Context, now time.Time) ([]queues.ServiceDay, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT service_id::text, location_id::text, service_date::text, min(service_start_at) FROM queue_tickets
		WHERE status = 'BOOKED' AND check_in_deadline_at < service_end_at AND service_end_at > $1 AND service_start_at < $1 + interval '1 day'
		GROUP BY service_id, location_id, service_date ORDER BY 1, 3`, now)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (queues.ServiceDay, error) {
		var item queues.ServiceDay
		err := row.Scan(&item.ServiceID, &item.LocationID, &item.Date, &item.StartAt)
		return item, err
	})
}

// Waiting returns booked and checked-in tickets in queue order, so the slice
// index equals the number of tickets ahead. Rows are not locked.
func (p Postgres) Waiting(ctx context.Context, serviceID, date string) ([]*queues.Ticket, error) {
	return p.tickets(ctx, `
		WHERE t.service_id = $1 AND t.service_date = $2::text::date AND t.status IN ('BOOKED', 'CHECKED_IN')
		ORDER BY t.booked_at, t.queue_sequence, t.id`, serviceID, date)
}

// LockReady locks the head of the ready queue. The caller needs exact
// positions, so it waits for concurrent changes instead of skipping them.
func (p Postgres) LockReady(ctx context.Context, serviceID, date string, limit int) ([]*queues.Ticket, error) {
	return p.tickets(ctx, `
		WHERE t.service_id = $1 AND t.service_date = $2::text::date AND t.status = 'CHECKED_IN'
		ORDER BY t.booked_at, t.queue_sequence, t.id LIMIT $3 FOR UPDATE OF t`, serviceID, date, limit)
}

// HadOpportunity reports whether the service really operated for the ticket's
// date: a compatible counter was open, or somebody managed to check in.
func (p Postgres) HadOpportunity(ctx context.Context, t *queues.Ticket) (bool, error) {
	var opportunity bool
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM counter_sessions cs JOIN counter_services link ON link.counter_id = cs.counter_id AND link.service_id = $1
			WHERE (cs.service_id IS NULL OR cs.service_id = $1) AND cs.opened_at < $3 AND coalesce(cs.closed_at, $3) > $2)
		OR EXISTS (SELECT FROM queue_tickets WHERE service_id = $1 AND service_date = $4::text::date AND checked_in_at IS NOT NULL)`,
		t.ServiceID, t.CheckInOpensAt, t.CheckInDeadlineAt, t.ServiceDate).Scan(&opportunity)
	return opportunity, err
}

// Gauges counts tickets that still need work. unsettled tickets belong to a
// service day that already ended, which needs a supervisor's attention.
func (p Postgres) Gauges(ctx context.Context, now time.Time) (active map[string]int, unsettled, sessions int, err error) {
	active = map[string]int{"BOOKED": 0, "CHECKED_IN": 0, "CALLED": 0, "SERVING": 0, "SKIPPED": 0}
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT status, count(*), count(*) FILTER (WHERE service_end_at < $1) FROM queue_tickets WHERE terminal_at IS NULL GROUP BY status`, now)
	if err != nil {
		return nil, 0, 0, err
	}
	var status string
	var count, late int
	if _, err = pgx.ForEachRow(rows, []any{&status, &count, &late}, func() error {
		active[status] = count
		unsettled += late
		return nil
	}); err != nil {
		return nil, 0, 0, err
	}
	err = p.DB.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM counter_sessions WHERE closed_at IS NULL`).Scan(&sessions)
	return active, unsettled, sessions, err
}
