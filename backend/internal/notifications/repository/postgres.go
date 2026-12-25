// Package repository persists alerts in PostgreSQL.
package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	notifications "github.com/safrizalaji16/antrein/backend/internal/notifications/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
)

type Postgres struct{ DB *db.DB }

var _ notifications.Repository = Postgres{}

func (p Postgres) Insert(ctx context.Context, n notifications.Notice, channel notifications.Channel, status notifications.Status, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO notifications (id, ticket_id, dedupe_key, channel, kind, status, occurred_at, resolved_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CASE WHEN $6 = 'PENDING' THEN NULL ELSE $8::timestamptz END, $8)
		ON CONFLICT (dedupe_key) DO NOTHING`,
		ids.New(), n.TicketID, n.DedupeKey(channel), string(channel), string(n.Kind), string(status), n.OccurredAt, now)
	return err
}

func (p Postgres) Recent(ctx context.Context, ticketID string, limit int) ([]notifications.Item, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT page.id::text, page.kind, page.occurred_at, intent.id::text
		FROM notifications page
		LEFT JOIN notifications intent ON intent.ticket_id = page.ticket_id AND intent.channel = 'BROWSER' AND intent.status = 'PENDING'
			AND intent.kind = page.kind AND intent.occurred_at = page.occurred_at
		WHERE page.ticket_id = $1 AND page.channel = 'IN_PAGE' ORDER BY page.occurred_at DESC, page.id DESC LIMIT $2`, ticketID, limit)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (notifications.Item, error) {
		var item notifications.Item
		err := row.Scan(&item.ID, &item.Kind, &item.OccurredAt, &item.BrowserIntentID)
		return item, err
	})
}

func (p Postgres) Resolve(ctx context.Context, ticketID, id string, status notifications.Status, now time.Time) (bool, error) {
	tag, err := p.DB.Q(ctx).Exec(ctx, `
		UPDATE notifications SET status = $3, resolved_at = $4 WHERE id = $2 AND ticket_id = $1 AND channel = 'BROWSER' AND status = 'PENDING'`, ticketID, id, string(status), now)
	return tag.RowsAffected() > 0, err
}

func (p Postgres) ExpirePending(ctx context.Context, before, now time.Time) (int64, error) {
	tag, err := p.DB.Q(ctx).Exec(ctx, `UPDATE notifications SET status = 'FAILED_FINAL', resolved_at = $2 WHERE status = 'PENDING' AND occurred_at < $1`, before, now)
	return tag.RowsAffected(), err
}
