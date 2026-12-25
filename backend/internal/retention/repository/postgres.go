// Package repository deletes expired rows from PostgreSQL.
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	retention "github.com/safrizalaji16/antrein/backend/internal/retention/domain"
)

type Postgres struct{ DB *db.DB }

var _ retention.Repository = Postgres{}

func (p Postgres) strings(ctx context.Context, sql string, arguments ...any) ([]string, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, sql, arguments...)
	return db.Collect(rows, err, pgx.RowTo[string])
}

// DueTickets never returns a nonterminal ticket: only terminal ones have a
// retention date. An unreviewed hold lapses at its review date.
func (p Postgres) DueTickets(ctx context.Context, now time.Time, limit int) ([]string, error) {
	return p.strings(ctx, `
		SELECT t.id::text FROM queue_tickets t WHERE t.retention_due_at <= $1 AND t.terminal_at IS NOT NULL
			AND NOT EXISTS (SELECT FROM legal_holds h WHERE h.ticket_id = t.id AND h.released_at IS NULL AND h.review_at > $1)
		ORDER BY t.retention_due_at, t.id LIMIT $2 FOR UPDATE OF t SKIP LOCKED`, now, limit)
}

// Aggregate totals the whole service day before its first ticket disappears.
// Later passes for the same day keep that complete row.
func (p Postgres) Aggregate(ctx context.Context, ticketIDs []string, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO ticket_daily_aggregates (service_id, location_id, service_date, created_count, completed_count, cancelled_count, no_show_count,
			online_count, walk_in_count, average_wait_minutes, average_service_minutes, created_at)
		SELECT service_id, location_id, service_date,
			CASE WHEN count(*) >= $2 THEN count(*) END,
			CASE WHEN count(*) FILTER (WHERE status = 'COMPLETED') >= $2 THEN count(*) FILTER (WHERE status = 'COMPLETED') END,
			CASE WHEN count(*) FILTER (WHERE status = 'CANCELLED') >= $2 THEN count(*) FILTER (WHERE status = 'CANCELLED') END,
			CASE WHEN count(*) FILTER (WHERE status = 'NO_SHOW') >= $2 THEN count(*) FILTER (WHERE status = 'NO_SHOW') END,
			CASE WHEN count(*) FILTER (WHERE source = 'ONLINE') >= $2 THEN count(*) FILTER (WHERE source = 'ONLINE') END,
			CASE WHEN count(*) FILTER (WHERE source = 'WALK_IN') >= $2 THEN count(*) FILTER (WHERE source = 'WALK_IN') END,
			CASE WHEN count(serving_at - checked_in_at) >= $2 THEN round(avg(extract(epoch FROM serving_at - checked_in_at)) / 60)::int END,
			CASE WHEN count(completed_at - serving_at) >= $2 THEN round(avg(extract(epoch FROM completed_at - serving_at)) / 60)::int END,
			$3
		FROM queue_tickets WHERE (service_id, service_date) IN (SELECT service_id, service_date FROM queue_tickets WHERE id = ANY ($1::uuid[]))
		GROUP BY service_id, location_id, service_date
		ON CONFLICT (service_id, service_date) DO NOTHING`, ticketIDs, retention.MinimumCell, now)
	return err
}

func (p Postgres) DeleteTickets(ctx context.Context, ticketIDs []string) error {
	for _, table := range []string{"notifications", "queue_calls", "queue_events", "legal_holds"} {
		if _, err := p.DB.Q(ctx).Exec(ctx, `DELETE FROM `+table+` WHERE ticket_id = ANY ($1::uuid[])`, ticketIDs); err != nil {
			return fmt.Errorf("delete %s: %w", table, err)
		}
	}
	_, err := p.DB.Q(ctx).Exec(ctx, `DELETE FROM queue_tickets WHERE id = ANY ($1::uuid[])`, ticketIDs)
	return err
}

func (p Postgres) AppendLedger(ctx context.Context, subjectType string, digests [][]byte, now time.Time) error {
	keys := make([]string, len(digests))
	for index := range digests {
		keys[index] = ids.New()
	}
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO deletion_ledger (id, subject_digest, subject_type, reason, deleted_at)
		SELECT id, digest, $3, $4, $5 FROM unnest($1::uuid[], $2::bytea[]) AS item (id, digest)`, keys, digests, subjectType, retention.Reason, now)
	return err
}

// AnonymizeUsers keeps the row so history still points at an actor reference
// that no longer identifies a person.
func (p Postgres) AnonymizeUsers(ctx context.Context, before, now time.Time, limit int) ([]string, error) {
	return p.strings(ctx, `
		UPDATE users SET name = 'Akun dihapus', login = 'deleted-' || id::text, password_hash = '!', last_login_at = NULL, anonymized_at = $2, updated_at = $2
		WHERE id IN (SELECT id FROM users WHERE status = 'INACTIVE' AND deactivated_at <= $1 AND anonymized_at IS NULL
			ORDER BY deactivated_at LIMIT $3 FOR UPDATE SKIP LOCKED)
		RETURNING id::text`, before, now, limit)
}

func (p Postgres) Purge(ctx context.Context, c retention.Cutoffs) (map[string]int64, error) {
	counts := map[string]int64{}
	for _, step := range []struct {
		class     string
		sql       string
		arguments []any
	}{
		{"idempotency_key", `DELETE FROM idempotency_keys WHERE expires_at <= $1`, []any{c.Now}},
		{"outbox_event", `DELETE FROM outbox_events WHERE published_at <= $1 OR dead_at <= $2`, []any{c.Published, c.DeadLetter}},
		{"realtime_event", `DELETE FROM realtime_events WHERE created_at <= $1`, []any{c.Realtime}},
		{"realtime_scope", `DELETE FROM realtime_scopes WHERE updated_at <= $1`, []any{c.Scope}},
		{"notification", `DELETE FROM notifications WHERE created_at <= $1`, []any{c.Notification}},
		{"auth_session", `DELETE FROM auth_session_families WHERE absolute_expires_at <= $1`, []any{c.Session}},
		{"audit_address", `UPDATE audit_logs SET ip_address = NULL, user_agent = NULL WHERE occurred_at <= $1 AND (ip_address IS NOT NULL OR user_agent IS NOT NULL)`, []any{c.AuditAddress}},
		{"audit_log", `DELETE FROM audit_logs WHERE occurred_at <= $1`, []any{c.Audit}},
		{"aggregate", `DELETE FROM ticket_daily_aggregates WHERE service_date <= $1::timestamptz::date`, []any{c.Aggregate}},
		{"deletion_ledger", `DELETE FROM deletion_ledger WHERE deleted_at <= $1`, []any{c.Ledger}},
		{"queue_sequence", `
			DELETE FROM queue_sequences q WHERE q.service_date <= $1::timestamptz::date
				AND NOT EXISTS (SELECT FROM queue_tickets t WHERE t.service_id = q.service_id AND t.service_date = q.service_date)`, []any{c.Sequence}},
	} {
		tag, err := p.DB.Q(ctx).Exec(ctx, step.sql, step.arguments...)
		if err != nil {
			return counts, fmt.Errorf("%s: %w", step.class, err)
		}
		counts[step.class] = tag.RowsAffected()
	}
	return counts, nil
}
