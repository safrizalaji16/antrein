// Package repository persists locations in PostgreSQL.
package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

type Postgres struct{ DB *db.DB }

var _ locations.Repository = Postgres{}

const selectLocation = `
	SELECT id, code, name, address, timezone, contact, arrival_instructions, allow_multi_service_tickets, display_recent_limit, status
	FROM locations `

func scan(row pgx.CollectableRow) (locations.Location, error) {
	var l locations.Location
	err := row.Scan(&l.ID, &l.Code, &l.Name, &l.Address, &l.Timezone, &l.Contact, &l.ArrivalInstructions, &l.AllowMultiService, &l.DisplayRecentLimit, &l.Status)
	return l, err
}

func (p Postgres) query(ctx context.Context, clause string, arguments ...any) ([]locations.Location, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectLocation+clause, arguments...)
	return db.Collect(rows, err, scan)
}

func (p Postgres) one(ctx context.Context, clause string, argument any) (locations.Location, error) {
	items, err := p.query(ctx, clause, argument)
	if err != nil {
		return locations.Location{}, err
	}
	if len(items) == 0 {
		return locations.Location{}, fault.ErrNotFound
	}
	return items[0], nil
}

func (p Postgres) List(ctx context.Context, scope []string) ([]locations.Location, error) {
	return p.query(ctx, `WHERE $1::uuid[] IS NULL OR id = ANY ($1) ORDER BY status, lower(name), id`, scope)
}

func (p Postgres) ListActive(ctx context.Context) ([]locations.Location, error) {
	return p.query(ctx, `WHERE status = 'ACTIVE' ORDER BY lower(name), id`)
}

func (p Postgres) Get(ctx context.Context, id string) (locations.Location, error) {
	return p.one(ctx, `WHERE id = $1`, id)
}

func (p Postgres) ByCode(ctx context.Context, code string) (locations.Location, error) {
	return p.one(ctx, `WHERE code = upper($1)`, code)
}

func (p Postgres) Share(ctx context.Context, id string) (locations.Location, error) {
	return p.one(ctx, `WHERE id = $1 FOR SHARE`, id)
}

func (p Postgres) Lock(ctx context.Context, id string) (locations.Location, error) {
	return p.one(ctx, `WHERE id = $1 FOR UPDATE`, id)
}

func (p Postgres) Insert(ctx context.Context, l locations.Location, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO locations (id, organization_id, code, name, address, timezone, contact, arrival_instructions,
			allow_multi_service_tickets, display_recent_limit, status, created_at, updated_at)
		SELECT $1, id, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $11 FROM organizations ORDER BY created_at LIMIT 1`,
		l.ID, l.Code, l.Name, l.Address, l.Timezone, l.Contact, l.ArrivalInstructions, l.AllowMultiService, l.DisplayRecentLimit, l.Status, now)
	if db.UniqueViolation(err) == "uq_locations_code" {
		return locations.ErrCodeTaken
	}
	return err
}

func (p Postgres) Update(ctx context.Context, l locations.Location, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		UPDATE locations SET name = $2, address = $3, timezone = $4, contact = $5, arrival_instructions = $6,
			allow_multi_service_tickets = $7, display_recent_limit = $8, status = $9, updated_at = $10
		WHERE id = $1`,
		l.ID, l.Name, l.Address, l.Timezone, l.Contact, l.ArrivalInstructions, l.AllowMultiService, l.DisplayRecentLimit, l.Status, now)
	return err
}

func (p Postgres) HasActiveTickets(ctx context.Context, id string) (bool, error) {
	var active bool
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM queue_tickets WHERE location_id = $1 AND terminal_at IS NULL)`, id).Scan(&active)
	return active, err
}
