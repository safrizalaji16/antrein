package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
)

const jobBatch = 100

func systemActor() auditapp.Actor {
	return auditapp.Actor{Type: audit.ActorSystem, System: "queue-deadline-worker", PolicyVersion: queues.PolicyVersion}
}

// CloseDeadlines settles BOOKED tickets whose promised deadline has passed.
// Each ticket is one short transaction, so a crash loses no completed work and
// a rerun repeats nothing.
func (s *Service) CloseDeadlines(ctx context.Context) (int, error) {
	due, err := s.Repo.DeadlinesDue(ctx, s.Now(), jobBatch)
	if err != nil {
		return 0, err
	}
	return s.each(ctx, due, s.closeDeadline)
}

// CloseRestores ends skipped tickets whose restore window has passed.
func (s *Service) CloseRestores(ctx context.Context) (int, error) {
	due, err := s.Repo.RestoresDue(ctx, s.Now(), jobBatch)
	if err != nil {
		return 0, err
	}
	return s.each(ctx, due, func(ctx context.Context, item queues.Due) error {
		ticket, err := s.Repo.Lock(ctx, item.TicketID)
		if err != nil {
			return err
		}
		return s.transition(ctx, ticket, change{event: queues.EventNoShow, publish: outbox.QueueNoShow, action: audit.ActionQueueNoShow, actor: systemActor(), reason: queues.ReasonRestoreExpired}, ticket.CloseRestoreWindow)
	})
}

// each isolates failures: one broken ticket cannot block the rest. Losing a
// race to a customer or officer is an expected outcome, not a failure.
func (s *Service) each(ctx context.Context, due []queues.Due, work func(ctx context.Context, item queues.Due) error) (int, error) {
	done := 0
	var failures []error
	for _, item := range due {
		err := s.Tx.InTx(ctx, func(ctx context.Context) error { return work(ctx, item) })
		switch {
		case err == nil:
			done++
		case errors.Is(err, queues.ErrInvalidTransition), errors.Is(err, queues.ErrStale), errors.Is(err, fault.ErrNotFound):
		default:
			failures = append(failures, fmt.Errorf("ticket %s: %w", item.TicketID, err))
		}
	}
	return done, errors.Join(failures...)
}

func (s *Service) closeDeadline(ctx context.Context, item queues.Due) error {
	ticket, err := s.Repo.Lock(ctx, item.TicketID)
	if err != nil {
		return err
	}
	now := s.Now()
	if ticket.Status != queues.Booked || now.Before(ticket.CheckInDeadlineAt) {
		return queues.ErrInvalidTransition
	}
	// The promise follows the latest estimate even if the refresh job was down.
	estimate, usable, err := s.estimate(ctx, ticket)
	if err != nil {
		return err
	}
	if usable && ticket.Promise(estimate) && now.Before(ticket.CheckInDeadlineAt) {
		if err := s.Repo.Save(ctx, ticket, queues.Booked, now); err != nil {
			return err
		}
		return s.Outbox.Append(ctx, outbox.Event{Type: outbox.QueueDeadlineExtended, TicketID: ticket.ID, LocationID: ticket.LocationID, ServiceIDs: []string{ticket.ServiceID}, ServiceDate: ticket.ServiceDate})
	}
	opportunity, err := s.opportunity(ctx, ticket)
	if err != nil {
		return err
	}
	c := change{event: queues.EventNoShow, publish: outbox.QueueNoShow, action: audit.ActionQueueNoShow, actor: systemActor(), reason: queues.ReasonDeadlinePassed}
	if !opportunity {
		c.event, c.publish, c.action, c.reason = queues.EventExpired, outbox.QueueExpired, audit.ActionQueueExpired, queues.ReasonNoOpportunity
	}
	return s.transition(ctx, ticket, c, func(now time.Time) error { return ticket.CloseCheckIn(now, opportunity) })
}

// estimate recomputes a ticket's call time. After service end no estimate can
// move the deadline, so it reports the estimate as unusable.
func (s *Service) estimate(ctx context.Context, ticket *queues.Ticket) (*time.Time, bool, error) {
	if !s.Now().Before(ticket.ServiceEndAt) {
		return nil, false, nil
	}
	location, err := s.Locations.Get(ctx, ticket.LocationID)
	if err != nil {
		return nil, false, err
	}
	today, _, err := s.today(location)
	if err != nil {
		return nil, false, err
	}
	load, err := s.load(ctx, ticket.ServiceID, ticket.ServiceDate, today)
	if err != nil {
		return nil, false, err
	}
	ahead, err := s.Repo.Ahead(ctx, ticket)
	return load.Estimate(s.Now(), ticket.ServiceStartAt, ahead), true, err
}

// opportunity is false when the service day was closed or never operated, in
// which case the customer is not blamed for the absence.
func (s *Service) opportunity(ctx context.Context, ticket *queues.Ticket) (bool, error) {
	operated, err := s.Repo.HadOpportunity(ctx, ticket)
	if err != nil || !operated {
		return false, err
	}
	service, err := s.Services.Get(ctx, ticket.ServiceID)
	if err != nil {
		return false, err
	}
	location, err := s.Locations.Get(ctx, ticket.LocationID)
	if err != nil {
		return false, err
	}
	day, err := s.day(ctx, location, service, ticket.ServiceDate)
	return day.Open, err
}

// A promise is refreshed when it is about to matter or has clearly slipped.
const (
	refreshHorizon = 30 * time.Minute
	refreshSlip    = 10 * time.Minute
)

// RefreshPromises moves deadlines later when the queue is slower than
// estimated, so nobody is marked absent because Antrein was too optimistic.
func (s *Service) RefreshPromises(ctx context.Context) (int, error) {
	days, err := s.Repo.PendingDays(ctx, s.Now())
	if err != nil {
		return 0, err
	}
	moved := 0
	var failures []error
	for _, item := range days {
		count := 0
		err := s.Tx.InTx(ctx, func(ctx context.Context) (err error) {
			count, err = s.refreshDay(ctx, item)
			return err
		})
		if err != nil {
			failures = append(failures, fmt.Errorf("service day %s/%s: %w", item.ServiceID, item.Date, err))
			continue
		}
		moved += count
	}
	return moved, errors.Join(failures...)
}

func (s *Service) refreshDay(ctx context.Context, item queues.ServiceDay) (int, error) {
	location, err := s.Locations.Get(ctx, item.LocationID)
	if err != nil {
		return 0, err
	}
	zone, err := location.Zone()
	if err != nil {
		return 0, err
	}
	if item.Date != schedules.Today(s.Now(), zone) {
		return 0, nil
	}
	load, err := s.load(ctx, item.ServiceID, item.Date, item.Date)
	if err != nil {
		return 0, err
	}
	// A momentary gap without counters must not rewrite every promise; the
	// deadline job settles those tickets when their time actually comes.
	if load.Estimate(s.Now(), item.StartAt, 0) == nil {
		return 0, nil
	}
	waiting, err := s.Repo.Waiting(ctx, item.ServiceID, item.Date)
	if err != nil {
		return 0, err
	}
	now, moved := s.Now(), 0
	for ahead, snapshot := range waiting {
		estimate, previous := load.Estimate(now, snapshot.ServiceStartAt, ahead), snapshot.CheckInDeadlineAt
		if !snapshot.Promise(estimate) || (previous.Sub(now) > refreshHorizon && snapshot.CheckInDeadlineAt.Sub(previous) < refreshSlip) {
			continue
		}
		ticket, err := s.Repo.Lock(ctx, snapshot.ID)
		if err != nil {
			return 0, err
		}
		if !ticket.Promise(estimate) {
			continue
		}
		if err := s.Repo.Save(ctx, ticket, queues.Booked, now); err != nil {
			return 0, err
		}
		moved++
	}
	if moved == 0 {
		return 0, nil
	}
	return moved, s.Outbox.Append(ctx, outbox.Event{Type: outbox.QueueDeadlineExtended, LocationID: item.LocationID, ServiceIDs: []string{item.ServiceID}, ServiceDate: item.Date})
}
