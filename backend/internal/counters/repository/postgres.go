// Package repository persists counters and sessions in PostgreSQL.
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	counters "github.com/safrizalaji16/antrein/backend/internal/counters/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

type Postgres struct{ DB *db.DB }

var _ counters.Repository = Postgres{}

const selectCounter = `
	SELECT c.id, c.location_id, c.number, c.name, c.status,
		ARRAY(SELECT service_id::text FROM counter_services WHERE counter_id = c.id ORDER BY service_id)
	FROM counters c `

func scanCounter(row pgx.CollectableRow) (counters.Counter, error) {
	var c counters.Counter
	err := row.Scan(&c.ID, &c.LocationID, &c.Number, &c.Name, &c.Status, &c.ServiceIDs)
	return c, err
}

const selectSession = `
	SELECT s.id, s.counter_id, c.number, c.name, s.location_id, s.officer_id, u.name, coalesce(s.service_id::text, ''),
		ARRAY(SELECT service_id::text FROM counter_services WHERE counter_id = s.counter_id ORDER BY service_id),
		s.status, s.opened_at, s.closed_at,
		EXISTS (SELECT FROM queue_tickets t WHERE t.assigned_counter_id = s.counter_id AND t.counter_session_id = s.id AND t.status IN ('CALLED', 'SERVING'))
	FROM counter_sessions s JOIN counters c ON c.id = s.counter_id JOIN users u ON u.id = s.officer_id `

func scanSession(row pgx.CollectableRow) (counters.Session, error) {
	var s counters.Session
	err := row.Scan(&s.ID, &s.CounterID, &s.CounterNumber, &s.CounterName, &s.LocationID, &s.OfficerID, &s.OfficerName, &s.ServiceID, &s.ServiceIDs, &s.Status, &s.OpenedAt, &s.ClosedAt, &s.Busy)
	return s, err
}

func (p Postgres) session(ctx context.Context, clause, argument string) (counters.Session, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectSession+clause, argument)
	items, err := db.Collect(rows, err, scanSession)
	if err != nil {
		return counters.Session{}, err
	}
	if len(items) == 0 {
		return counters.Session{}, fault.ErrNotFound
	}
	return items[0], nil
}

func (p Postgres) List(ctx context.Context, scope []string, locationID string) ([]counters.Counter, error) {
	const filter = `($1::uuid[] IS NULL OR c.location_id = ANY ($1)) AND ($2::text = '' OR c.location_id = nullif($2::text, '')::uuid)`
	rows, err := p.DB.Q(ctx).Query(ctx, selectCounter+`WHERE `+filter+` ORDER BY c.location_id, c.number`, scope, locationID)
	items, err := db.Collect(rows, err, scanCounter)
	if err != nil {
		return nil, err
	}
	rows, err = p.DB.Q(ctx).Query(ctx, selectSession+`WHERE s.status = 'ACTIVE' AND `+filter, scope, locationID)
	sessions, err := db.Collect(rows, err, scanSession)
	if err != nil {
		return nil, err
	}
	for index := range items {
		for session := range sessions {
			if sessions[session].CounterID == items[index].ID {
				items[index].Session = &sessions[session]
			}
		}
	}
	return items, nil
}

func (p Postgres) Lock(ctx context.Context, id string) (counters.Counter, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectCounter+`WHERE c.id = $1 FOR UPDATE OF c`, id)
	items, err := db.Collect(rows, err, scanCounter)
	if err != nil {
		return counters.Counter{}, err
	}
	if len(items) == 0 {
		return counters.Counter{}, fault.ErrNotFound
	}
	session, err := p.session(ctx, `WHERE s.counter_id = $1 AND s.status = 'ACTIVE'`, id)
	switch {
	case err == nil:
		items[0].Session = &session
	case !errors.Is(err, fault.ErrNotFound):
		return counters.Counter{}, err
	}
	return items[0], nil
}

func duplicate(err error) error {
	switch db.UniqueViolation(err) {
	case "uq_counters_number":
		return counters.ErrNumberTaken
	case "uq_active_counter_session":
		return counters.ErrSessionActive
	case "uq_active_officer_session":
		return counters.ErrOfficerBusy
	}
	return err
}

func (p Postgres) Insert(ctx context.Context, c counters.Counter, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `INSERT INTO counters (id, location_id, number, name, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $6)`,
		c.ID, c.LocationID, c.Number, c.Name, c.Status, now)
	return duplicate(err)
}

func (p Postgres) Update(ctx context.Context, c counters.Counter, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE counters SET number = $2, name = $3, status = $4, updated_at = $5 WHERE id = $1`, c.ID, c.Number, c.Name, c.Status, now)
	return duplicate(err)
}

// AddService only accepts a service from the counter's own location.
func (p Postgres) AddService(ctx context.Context, c counters.Counter, serviceID string) error {
	tag, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO counter_services (counter_id, service_id, location_id) SELECT $1, id, location_id FROM services WHERE id = $2 AND location_id = $3`, c.ID, serviceID, c.LocationID)
	if err == nil && tag.RowsAffected() == 0 {
		return fault.InvalidField("serviceIds", "Layanan tidak ada di lokasi ini.")
	}
	return err
}

func (p Postgres) RemoveService(ctx context.Context, counterID, serviceID string) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `DELETE FROM counter_services WHERE counter_id = $1 AND service_id = $2`, counterID, serviceID)
	return err
}

func (p Postgres) InsertSession(ctx context.Context, s counters.Session) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO counter_sessions (id, counter_id, location_id, officer_id, service_id, status, opened_at)
		VALUES ($1, $2, $3, $4, nullif($5::text, '')::uuid, $6, $7)`, s.ID, s.CounterID, s.LocationID, s.OfficerID, s.ServiceID, s.Status, s.OpenedAt)
	return duplicate(err)
}

func (p Postgres) LockSession(ctx context.Context, id string) (counters.Session, error) {
	return p.session(ctx, `WHERE s.id = $1 FOR UPDATE OF s`, id)
}

func (p Postgres) ActiveSessionOf(ctx context.Context, officerID string) (counters.Session, error) {
	return p.session(ctx, `WHERE s.officer_id = $1 AND s.status = 'ACTIVE'`, officerID)
}

func (p Postgres) LockActiveSessionOf(ctx context.Context, officerID string) (counters.Session, error) {
	return p.session(ctx, `WHERE s.officer_id = $1 AND s.status = 'ACTIVE' FOR UPDATE OF s`, officerID)
}

func (p Postgres) CloseSession(ctx context.Context, id string, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE counter_sessions SET status = 'CLOSED', closed_at = $2 WHERE id = $1 AND status = 'ACTIVE'`, id, now)
	return err
}
