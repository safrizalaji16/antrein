// Package repository computes operational reports in PostgreSQL.
package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	reports "github.com/safrizalaji16/antrein/backend/internal/reports/domain"
)

type Postgres struct{ DB *db.DB }

var _ reports.Repository = Postgres{}

// scope selects the tickets of a filter. The session names the officer.
const scope = `
	FROM queue_tickets t JOIN locations l ON l.id = t.location_id LEFT JOIN counter_sessions cs ON cs.id = t.counter_session_id
	WHERE t.service_date BETWEEN $1::text::date AND $2::text::date
		AND ($3::uuid[] IS NULL OR t.location_id = ANY ($3))
		AND ($4::text = '' OR t.location_id = nullif($4::text, '')::uuid)
		AND ($5::text = '' OR t.service_id = nullif($5::text, '')::uuid)
		AND ($6::text = '' OR cs.officer_id = nullif($6::text, '')::uuid)
		AND ($7::text = '' OR t.status = $7) `

// The grouping levels of Tickets, as PostgreSQL numbers them: one bit for each
// of date, location, and service that a row sums over.
const (
	levelDay      = 0b000
	levelLocation = 0b101
	levelService  = 0b110
	levelTotal    = 0b111
)

func arguments(f reports.Filter) []any {
	return []any{f.From, f.To, f.Locations, f.LocationID, f.ServiceID, f.OfficerID, f.Status}
}

// Tickets reads the selected tickets once, whatever the number of groupings,
// because a report can cover a year. It takes only the columns that it needs.
func (p Postgres) Tickets(ctx context.Context, f reports.Filter) (reports.Tickets, error) {
	output := reports.Tickets{Days: []reports.DayRow{}, Services: []reports.GroupRow{}, Locations: []reports.GroupRow{}}
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT g.level, coalesce(g.service_date::text, ''), coalesce(l.id::text, ''), coalesce(l.name, ''), coalesce(s.id::text, ''), coalesce(s.name, ''),
			g.created, g.online, g.walk_in, g.completed, g.cancelled, g.skipped, g.no_show, g.expired,
			g.average_wait, g.median_wait, g.average_service, g.median_service, g.median_error, g.consumed, g.capacity
		FROM (
			SELECT grouping(service_date, location_id, service_id) AS level, service_date, location_id, service_id, count(*) AS created,
				count(*) FILTER (WHERE source = 'ONLINE') AS online, count(*) FILTER (WHERE source = 'WALK_IN') AS walk_in,
				count(*) FILTER (WHERE status = 'COMPLETED') AS completed, count(*) FILTER (WHERE status = 'CANCELLED') AS cancelled,
				count(*) FILTER (WHERE skipped) AS skipped, count(*) FILTER (WHERE status = 'NO_SHOW') AS no_show, count(*) FILTER (WHERE status = 'EXPIRED') AS expired,
				round(avg(wait))::int AS average_wait, round(percentile_cont(0.5) WITHIN GROUP (ORDER BY wait))::int AS median_wait,
				round(avg(service))::int AS average_service, round(percentile_cont(0.5) WITHIN GROUP (ORDER BY service))::int AS median_service,
				round(percentile_cont(0.5) WITHIN GROUP (ORDER BY error))::int AS median_error,
				count(*) FILTER (WHERE consumed) AS consumed, coalesce(max(capacity), 0) AS capacity
			FROM (
				SELECT t.service_date, t.location_id, t.service_id, t.source, t.status, t.skipped_at IS NOT NULL AS skipped, t.capacity_released_at IS NULL AS consumed,
					extract(epoch FROM t.serving_at - t.checked_in_at)::float8 AS wait, extract(epoch FROM t.completed_at - t.serving_at)::float8 AS service,
					abs(extract(epoch FROM t.called_at - t.estimated_call_at))::float8 AS error, (t.policy_snapshot ->> 'capacity')::int AS capacity
				`+scope+`) base
			GROUP BY GROUPING SETS ((), (service_date, location_id, service_id), (location_id), (service_id))) g
		LEFT JOIN locations l ON l.id = g.location_id LEFT JOIN services s ON s.id = g.service_id
		ORDER BY g.service_date, l.name, s.name, l.id, s.id`, arguments(f)...)
	if err != nil {
		return output, err
	}
	// A service day's capacity counts once, however many tickets the day has.
	total, byLocation, byService := 0, map[string]int{}, map[string]int{}
	var level int
	var date, locationID, locationName, serviceID, serviceName string
	var m reports.Measures
	_, err = pgx.ForEachRow(rows, []any{&level, &date, &locationID, &locationName, &serviceID, &serviceName,
		&m.Created, &m.Online, &m.WalkIn, &m.Completed, &m.Cancelled, &m.Skipped, &m.NoShow, &m.Expired,
		&m.AverageWaitSeconds, &m.MedianWaitSeconds, &m.AverageServiceSeconds, &m.MedianServiceSeconds, &m.MedianEstimateErrorSeconds, &m.Consumed, &m.Capacity}, func() error {
		switch level {
		case levelDay:
			total += m.Capacity
			byLocation[locationID] += m.Capacity
			byService[serviceID] += m.Capacity
			output.Days = append(output.Days, reports.DayRow{Date: date, LocationName: locationName, ServiceID: serviceID, ServiceName: serviceName, Measures: m})
		case levelLocation:
			output.Locations = append(output.Locations, reports.GroupRow{ID: locationID, Name: locationName, Measures: m})
		case levelService:
			output.Services = append(output.Services, reports.GroupRow{ID: serviceID, Name: serviceName, Measures: m})
		case levelTotal:
			output.Summary = m
		}
		return nil
	})
	output.Summary.Capacity = total
	output.Summary.Finish()
	for index := range output.Days {
		output.Days[index].Finish()
	}
	for index := range output.Locations {
		output.Locations[index].Capacity = byLocation[output.Locations[index].ID]
		output.Locations[index].Finish()
	}
	for index := range output.Services {
		output.Services[index].Capacity = byService[output.Services[index].ID]
		output.Services[index].Finish()
	}
	return output, err
}

func (p Postgres) Hours(ctx context.Context, f reports.Filter) ([]reports.HourRow, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT extract(hour FROM moment AT TIME ZONE timezone)::int AS hour, count(*) FILTER (WHERE registered), count(*) FILTER (WHERE NOT registered)
		FROM (SELECT l.timezone, t.booked_at, t.checked_in_at `+scope+`) base
		CROSS JOIN LATERAL (VALUES (booked_at, true), (checked_in_at, false)) moments (moment, registered)
		WHERE moment IS NOT NULL GROUP BY hour ORDER BY hour`, arguments(f)...)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (reports.HourRow, error) {
		var item reports.HourRow
		err := row.Scan(&item.Hour, &item.Registered, &item.Arrived)
		return item, err
	})
}

// Officers groups by officer and counter. Calls include tickets that were
// skipped and therefore no longer point at a session.
func (p Postgres) Officers(ctx context.Context, f reports.Filter) ([]reports.OfficerRow, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		WITH calls AS (
			SELECT q.actor_id AS officer_id, q.counter_id, count(*) AS total
			FROM queue_calls q JOIN queue_tickets t ON t.id = q.ticket_id
			WHERE t.service_date BETWEEN $1::text::date AND $2::text::date AND ($3::uuid[] IS NULL OR t.location_id = ANY ($3))
				AND ($4::text = '' OR t.location_id = nullif($4::text, '')::uuid) AND ($5::text = '' OR t.service_id = nullif($5::text, '')::uuid)
				AND ($6::text = '' OR q.actor_id = nullif($6::text, '')::uuid) AND ($7::text = '' OR t.status = $7)
			GROUP BY q.actor_id, q.counter_id),
		done AS (
			SELECT cs.officer_id, cs.counter_id, count(*) AS total, round(avg(extract(epoch FROM t.completed_at - t.serving_at)))::int AS average,
				round(percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM t.completed_at - t.serving_at)))::int AS median
			FROM queue_tickets t JOIN counter_sessions cs ON cs.id = t.counter_session_id
			WHERE t.status = 'COMPLETED' AND t.service_date BETWEEN $1::text::date AND $2::text::date AND ($3::uuid[] IS NULL OR t.location_id = ANY ($3))
				AND ($4::text = '' OR t.location_id = nullif($4::text, '')::uuid) AND ($5::text = '' OR t.service_id = nullif($5::text, '')::uuid)
				AND ($6::text = '' OR cs.officer_id = nullif($6::text, '')::uuid) AND ($7::text = '' OR t.status = $7)
			GROUP BY cs.officer_id, cs.counter_id)
		SELECT u.id::text, u.name, c.number, l.name, coalesce(calls.total, 0), coalesce(done.total, 0), done.average, done.median
		FROM calls FULL JOIN done USING (officer_id, counter_id)
		JOIN users u ON u.id = officer_id JOIN counters c ON c.id = counter_id JOIN locations l ON l.id = c.location_id
		ORDER BY coalesce(done.total, 0) DESC, u.name, c.number`, arguments(f)...)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (reports.OfficerRow, error) {
		var item reports.OfficerRow
		err := row.Scan(&item.OfficerID, &item.OfficerName, &item.CounterNumber, &item.LocationName, &item.Calls, &item.Completed, &item.AverageServiceSeconds, &item.MedianServiceSeconds)
		return item, err
	})
}

func (p Postgres) Archive(ctx context.Context, f reports.Filter) ([]reports.ArchiveRow, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT a.service_date::text, l.name, s.name, a.created_count, a.completed_count, a.cancelled_count, a.no_show_count, a.online_count, a.walk_in_count,
			a.average_wait_minutes, a.average_service_minutes
		FROM ticket_daily_aggregates a JOIN locations l ON l.id = a.location_id JOIN services s ON s.id = a.service_id
		WHERE a.service_date BETWEEN $1::text::date AND $2::text::date AND ($3::uuid[] IS NULL OR a.location_id = ANY ($3))
			AND ($4::text = '' OR a.location_id = nullif($4::text, '')::uuid) AND ($5::text = '' OR a.service_id = nullif($5::text, '')::uuid)
		ORDER BY a.service_date, l.name, s.name`, f.From, f.To, f.Locations, f.LocationID, f.ServiceID)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (reports.ArchiveRow, error) {
		var item reports.ArchiveRow
		err := row.Scan(&item.Date, &item.LocationName, &item.ServiceName, &item.Created, &item.Completed, &item.Cancelled, &item.NoShow, &item.Online, &item.WalkIn, &item.AverageWaitMinutes, &item.AverageServiceMinutes)
		return item, err
	})
}
