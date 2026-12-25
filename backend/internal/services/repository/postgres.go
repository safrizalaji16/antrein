// Package repository persists services in PostgreSQL.
package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	services "github.com/safrizalaji16/antrein/backend/internal/services/domain"
)

type Postgres struct{ DB *db.DB }

var _ services.Repository = Postgres{}

const selectService = `
	SELECT s.id, s.location_id, s.code, s.prefix, s.name, s.description, s.requirements, s.expected_duration_minutes, s.daily_capacity,
		s.booking_horizon_days, s.registration_cutoff_minutes, s.check_in_opens_before_minutes, s.arrival_tolerance_minutes, s.fields, s.status,
		(SELECT count(*) FROM queue_tickets t WHERE t.service_id = s.id AND t.terminal_at IS NULL)
	FROM services s `

func scan(row pgx.CollectableRow) (services.Service, error) {
	var s services.Service
	var fields []byte
	if err := row.Scan(&s.ID, &s.LocationID, &s.Code, &s.Prefix, &s.Name, &s.Description, &s.Requirements, &s.DurationMinutes, &s.Capacity,
		&s.HorizonDays, &s.CutoffMinutes, &s.OpensBeforeMinutes, &s.ToleranceMinutes, &fields, &s.Status, &s.ActiveTickets); err != nil {
		return s, err
	}
	if err := json.Unmarshal(fields, &s.Fields); err != nil {
		return s, fmt.Errorf("decode service fields: %w", err)
	}
	return s, nil
}

func (p Postgres) query(ctx context.Context, clause string, arguments ...any) ([]services.Service, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectService+clause, arguments...)
	return db.Collect(rows, err, scan)
}

func (p Postgres) one(ctx context.Context, clause, id string) (services.Service, error) {
	items, err := p.query(ctx, clause, id)
	if err != nil {
		return services.Service{}, err
	}
	if len(items) == 0 {
		return services.Service{}, fault.ErrNotFound
	}
	return items[0], nil
}

func (p Postgres) List(ctx context.Context, scope []string, locationID string) ([]services.Service, error) {
	return p.query(ctx, `
		WHERE ($1::uuid[] IS NULL OR s.location_id = ANY ($1)) AND ($2::text = '' OR s.location_id = nullif($2::text, '')::uuid)
		ORDER BY s.status, lower(s.name), s.id`, scope, locationID)
}

func (p Postgres) ActiveAt(ctx context.Context, locationID string) ([]services.Service, error) {
	return p.query(ctx, `WHERE s.location_id = $1 AND s.status = 'ACTIVE' ORDER BY lower(s.name), s.id`, locationID)
}

func (p Postgres) Get(ctx context.Context, id string) (services.Service, error) {
	return p.one(ctx, `WHERE s.id = $1`, id)
}

func (p Postgres) Share(ctx context.Context, id string) (services.Service, error) {
	return p.one(ctx, `WHERE s.id = $1 FOR SHARE OF s`, id)
}

func (p Postgres) Lock(ctx context.Context, id string) (services.Service, error) {
	return p.one(ctx, `WHERE s.id = $1 FOR UPDATE OF s`, id)
}

// LockAll locks in primary-key order so two location-wide changes cannot
// deadlock each other.
func (p Postgres) LockAll(ctx context.Context, locationID string) ([]services.Service, error) {
	return p.query(ctx, `WHERE s.location_id = $1 ORDER BY s.id FOR UPDATE OF s`, locationID)
}

func duplicate(err error) error {
	switch db.UniqueViolation(err) {
	case "uq_services_code":
		return services.ErrCodeTaken
	case "uq_services_prefix":
		return services.ErrPrefixTaken
	}
	return err
}

func fieldsOf(s services.Service) []byte {
	if len(s.Fields) == 0 {
		return []byte("[]")
	}
	encoded, err := json.Marshal(s.Fields)
	if err != nil {
		panic(fmt.Sprintf("encode service fields: %v", err)) // plain strings and integers always encode
	}
	return encoded
}

func (p Postgres) Insert(ctx context.Context, s services.Service, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO services (id, location_id, code, prefix, name, description, requirements, expected_duration_minutes, daily_capacity,
			booking_horizon_days, registration_cutoff_minutes, check_in_opens_before_minutes, arrival_tolerance_minutes, fields, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $16)`,
		s.ID, s.LocationID, s.Code, s.Prefix, s.Name, s.Description, s.Requirements, s.DurationMinutes, s.Capacity,
		s.HorizonDays, s.CutoffMinutes, s.OpensBeforeMinutes, s.ToleranceMinutes, fieldsOf(s), s.Status, now)
	return duplicate(err)
}

func (p Postgres) Update(ctx context.Context, s services.Service, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		UPDATE services SET prefix = $2, name = $3, description = $4, requirements = $5, expected_duration_minutes = $6, daily_capacity = $7,
			booking_horizon_days = $8, registration_cutoff_minutes = $9, check_in_opens_before_minutes = $10, arrival_tolerance_minutes = $11,
			fields = $12, status = $13, updated_at = $14
		WHERE id = $1`,
		s.ID, s.Prefix, s.Name, s.Description, s.Requirements, s.DurationMinutes, s.Capacity,
		s.HorizonDays, s.CutoffMinutes, s.OpensBeforeMinutes, s.ToleranceMinutes, fieldsOf(s), s.Status, now)
	return duplicate(err)
}
