// Package repository persists schedules and date exceptions in PostgreSQL.
package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
)

type Postgres struct{ DB *db.DB }

var _ schedules.Repository = Postgres{}

func clockOf(value *string) *schedules.Clock {
	if value == nil {
		return nil
	}
	parsed, ok := schedules.ParseClock(*value)
	if !ok {
		return nil
	}
	return &parsed
}

func textOf(value *schedules.Clock) *string {
	if value == nil {
		return nil
	}
	text := value.String()
	return &text
}

func (p Postgres) Weekly(ctx context.Context, serviceIDs []string) (map[string][]schedules.Weekly, error) {
	type row struct {
		serviceID string
		item      schedules.Weekly
	}
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT service_id, weekday, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI'), capacity_override
		FROM service_schedules WHERE service_id = ANY ($1) ORDER BY service_id, weekday`, serviceIDs)
	items, err := db.Collect(rows, err, func(source pgx.CollectableRow) (row, error) {
		var output row
		var start, end string
		err := source.Scan(&output.serviceID, &output.item.Weekday, &start, &end, &output.item.Capacity)
		output.item.Start, output.item.End = *clockOf(&start), *clockOf(&end)
		return output, err
	})
	if err != nil {
		return nil, err
	}
	output := make(map[string][]schedules.Weekly, len(serviceIDs))
	for _, item := range items {
		output[item.serviceID] = append(output[item.serviceID], item.item)
	}
	return output, nil
}

func (p Postgres) ReplaceWeekly(ctx context.Context, serviceID string, weekly []schedules.Weekly, now time.Time) error {
	if _, err := p.DB.Q(ctx).Exec(ctx, `DELETE FROM service_schedules WHERE service_id = $1`, serviceID); err != nil {
		return err
	}
	for _, item := range weekly {
		if _, err := p.DB.Q(ctx).Exec(ctx, `
			INSERT INTO service_schedules (id, service_id, weekday, start_time, end_time, capacity_override, created_at, updated_at)
			VALUES ($1, $2, $3, $4::text::time, $5::text::time, $6, $7, $7)`,
			ids.New(), serviceID, item.Weekday, item.Start.String(), item.End.String(), item.Capacity, now); err != nil {
			return err
		}
	}
	return nil
}

const selectException = `
	SELECT h.id, h.location_id, coalesce(h.service_id::text, ''), coalesce(s.name, ''), h.service_date::text, h.kind,
		to_char(h.start_time, 'HH24:MI'), to_char(h.end_time, 'HH24:MI'), h.capacity_override, h.public_note, h.created_by,
		EXISTS (SELECT FROM users u JOIN role_permissions rp ON rp.role_id = u.role_id WHERE u.id = h.created_by AND rp.permission = 'schedules.manage'), h.created_at
	FROM holidays h LEFT JOIN services s ON s.id = h.service_id `

func scanException(row pgx.CollectableRow) (schedules.Exception, error) {
	var e schedules.Exception
	var start, end *string
	err := row.Scan(&e.ID, &e.LocationID, &e.ServiceID, &e.ServiceName, &e.Date, &e.Kind, &start, &end, &e.Capacity, &e.Note, &e.CreatedBy, &e.CreatedByAdmin, &e.CreatedAt)
	e.Start, e.End = clockOf(start), clockOf(end)
	return e, err
}

// Exceptions lists active exceptions from a date, optionally up to another.
func (p Postgres) Exceptions(ctx context.Context, locationID, from, to string) ([]schedules.Exception, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectException+`
		WHERE h.location_id = $1 AND h.status = 'ACTIVE' AND h.service_date >= $2::text::date AND ($3::text = '' OR h.service_date <= nullif($3::text, '')::date)
		ORDER BY h.service_date, h.service_id NULLS FIRST`, locationID, from, to)
	return db.Collect(rows, err, scanException)
}

func (p Postgres) ExceptionByID(ctx context.Context, id string) (schedules.Exception, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectException+`WHERE h.id = $1 AND h.status = 'ACTIVE'`, id)
	items, err := db.Collect(rows, err, scanException)
	if err != nil {
		return schedules.Exception{}, err
	}
	if len(items) == 0 {
		return schedules.Exception{}, fault.ErrNotFound
	}
	return items[0], nil
}

func (p Postgres) InsertException(ctx context.Context, e schedules.Exception) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO holidays (id, location_id, service_id, service_date, kind, start_time, end_time, capacity_override, public_note, created_by, created_at, updated_at)
		VALUES ($1, $2, nullif($3::text, '')::uuid, $4::text::date, $5, $6::text::time, $7::text::time, $8, $9, $10, $11, $11)`,
		e.ID, e.LocationID, e.ServiceID, e.Date, string(e.Kind), textOf(e.Start), textOf(e.End), e.Capacity, e.Note, e.CreatedBy, e.CreatedAt)
	if db.UniqueViolation(err) == "uq_holidays_scope" {
		return schedules.ErrExceptionExists
	}
	return err
}

func (p Postgres) DeactivateException(ctx context.Context, id string, now time.Time) error {
	tag, err := p.DB.Q(ctx).Exec(ctx, `UPDATE holidays SET status = 'INACTIVE', updated_at = $2 WHERE id = $1 AND status = 'ACTIVE'`, id, now)
	if err == nil && tag.RowsAffected() == 0 {
		return fault.ErrNotFound
	}
	return err
}

func (p Postgres) Consumed(ctx context.Context, serviceIDs []string, from string) (map[string]map[string]int, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT service_id::text, service_date::text, count(*) FROM queue_tickets
		WHERE service_id = ANY ($1) AND service_date >= $2::text::date AND capacity_released_at IS NULL
		GROUP BY service_id, service_date`, serviceIDs, from)
	if err != nil {
		return nil, err
	}
	output := map[string]map[string]int{}
	var serviceID, date string
	var count int
	_, err = pgx.ForEachRow(rows, []any{&serviceID, &date, &count}, func() error {
		if output[serviceID] == nil {
			output[serviceID] = map[string]int{}
		}
		output[serviceID][date] = count
		return nil
	})
	return output, err
}

func (p Postgres) ActiveTickets(ctx context.Context, serviceIDs []string, date string) (int, error) {
	var count int
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT count(*) FROM queue_tickets WHERE service_id = ANY ($1) AND service_date = $2::text::date AND terminal_at IS NULL`, serviceIDs, date).Scan(&count)
	return count, err
}
