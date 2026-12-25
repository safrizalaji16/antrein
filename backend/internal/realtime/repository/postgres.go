// Package repository stores realtime hints and consumes the outbox.
package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	realtime "github.com/safrizalaji16/antrein/backend/internal/realtime/domain"
)

type Postgres struct{ DB *db.DB }

var _ realtime.Repository = Postgres{}

// dispatcherLock serializes dispatchers so hint sequence numbers become
// visible in commit order. A tailing reader can then never skip a hint.
const dispatcherLock = 4_190_004

// ClaimPending returns due events in order, or nothing while another worker is
// dispatching.
func (p Postgres) ClaimPending(ctx context.Context, now time.Time, limit int) ([]realtime.Pending, error) {
	var acquired bool
	if err := p.DB.Q(ctx).QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, dispatcherLock).Scan(&acquired); err != nil || !acquired {
		return nil, err
	}
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT id::text, event_type, coalesce(ticket_id::text, ''), location_id::text, payload, occurred_at, attempt_count FROM outbox_events
		WHERE published_at IS NULL AND dead_at IS NULL AND next_attempt_at <= $1 ORDER BY id LIMIT $2 FOR UPDATE SKIP LOCKED`, now, limit)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (realtime.Pending, error) {
		var item realtime.Pending
		var raw []byte
		if err := row.Scan(&item.ID, &item.Type, &item.TicketID, &item.LocationID, &raw, &item.OccurredAt, &item.Attempts); err != nil {
			return item, err
		}
		var payload outbox.Payload
		item.Malformed = json.Unmarshal(raw, &payload)
		item.ServiceIDs, item.ServiceDate = payload.ServiceIDs, payload.ServiceDate
		return item, nil
	})
}

// OpenDates lists dates that still have customers watching.
func (p Postgres) OpenDates(ctx context.Context, serviceIDs []string) (map[string][]string, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT DISTINCT service_id::text, service_date::text FROM queue_tickets WHERE service_id = ANY ($1::uuid[]) AND terminal_at IS NULL`, serviceIDs)
	if err != nil {
		return nil, err
	}
	output := map[string][]string{}
	var serviceID, date string
	_, err = pgx.ForEachRow(rows, []any{&serviceID, &date}, func() error {
		output[serviceID] = append(output[serviceID], date)
		return nil
	})
	return output, err
}

func (p Postgres) Append(ctx context.Context, outboxID string, route realtime.Route, occurredAt, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		WITH scoped AS (
			INSERT INTO realtime_scopes (scope, version, updated_at) VALUES ($3, 1, $6)
			ON CONFLICT (scope) DO UPDATE SET version = realtime_scopes.version + 1, updated_at = EXCLUDED.updated_at
			RETURNING version)
		INSERT INTO realtime_events (event_id, outbox_id, scope, scope_version, event_type, occurred_at, created_at)
		SELECT $1, $2, $3, version, $4, $5, $6 FROM scoped`,
		ids.New(), outboxID, route.Scope, route.Event, occurredAt, now)
	return err
}

func (p Postgres) MarkPublished(ctx context.Context, id string, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE outbox_events SET published_at = $2, attempt_count = attempt_count + 1, last_error = NULL WHERE id = $1`, id, now)
	return err
}

func (p Postgres) MarkFailed(ctx context.Context, id, reason string, next time.Time, dead *time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		UPDATE outbox_events SET attempt_count = attempt_count + 1, last_error = $2, next_attempt_at = $3, dead_at = $4 WHERE id = $1`, id, reason, next, dead)
	return err
}

func (p Postgres) Lag(ctx context.Context, now time.Time) (pending int, oldest time.Duration, dead int, err error) {
	var since *time.Time
	err = p.DB.Q(ctx).QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE published_at IS NULL AND dead_at IS NULL), min(occurred_at) FILTER (WHERE published_at IS NULL AND dead_at IS NULL),
			count(*) FILTER (WHERE dead_at IS NOT NULL) FROM outbox_events WHERE published_at IS NULL`).Scan(&pending, &since, &dead)
	if since != nil {
		oldest = max(now.Sub(*since), 0)
	}
	return pending, oldest, dead, err
}

// Stalled ignores events that failed and wait for their next attempt: those
// prove that a worker is running.
func (p Postgres) Stalled(ctx context.Context, before time.Time) (bool, error) {
	var stalled bool
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM outbox_events WHERE published_at IS NULL AND dead_at IS NULL AND next_attempt_at <= $1)`, before).Scan(&stalled)
	return stalled, err
}

func (p Postgres) Watermark(ctx context.Context) (int64, error) {
	var seq int64
	err := p.DB.Q(ctx).QueryRow(ctx, `SELECT coalesce(max(seq), 0) FROM realtime_events`).Scan(&seq)
	return seq, err
}

const selectHint = `SELECT seq, event_id::text, scope, scope_version, event_type, occurred_at FROM realtime_events `

func scanHint(row pgx.CollectableRow) (realtime.Hint, error) {
	var hint realtime.Hint
	err := row.Scan(&hint.Seq, &hint.EventID, &hint.Scope, &hint.Version, &hint.Event, &hint.OccurredAt)
	return hint, err
}

func (p Postgres) After(ctx context.Context, seq int64, limit int) ([]realtime.Hint, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectHint+`WHERE seq > $1 ORDER BY seq LIMIT $2`, seq, limit)
	return db.Collect(rows, err, scanHint)
}

func (p Postgres) Cursor(ctx context.Context, eventID, scope string, since time.Time) (int64, bool, error) {
	var seq int64
	err := p.DB.Q(ctx).QueryRow(ctx, `SELECT seq FROM realtime_events WHERE event_id = $1 AND scope = $2 AND created_at >= $3`, eventID, scope, since).Scan(&seq)
	if db.NoRows(err) {
		return 0, false, nil
	}
	return seq, err == nil, err
}

func (p Postgres) Replay(ctx context.Context, scope string, after, until int64, limit int) ([]realtime.Hint, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectHint+`WHERE scope = $1 AND seq > $2 AND seq <= $3 ORDER BY seq LIMIT $4`, scope, after, until, limit)
	return db.Collect(rows, err, scanHint)
}

func (p Postgres) ScopeVersion(ctx context.Context, scope string) (int64, error) {
	var version int64
	err := p.DB.Q(ctx).QueryRow(ctx, `SELECT coalesce((SELECT version FROM realtime_scopes WHERE scope = $1), 0)`, scope).Scan(&version)
	return version, err
}
