// Package app creates alerts from committed queue events and tracks delivery.
package app

import (
	"context"
	"fmt"

	notifications "github.com/safrizalaji16/antrein/backend/internal/notifications/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	queuesapp "github.com/safrizalaji16/antrein/backend/internal/queues/app"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
	realtime "github.com/safrizalaji16/antrein/backend/internal/realtime/domain"
)

// Tickets resolves public capabilities.
type Tickets interface {
	ResolveTicket(ctx context.Context, token string) (string, error)
}

type Service struct {
	Repo    notifications.Repository
	Queue   queues.Repository
	Tickets Tickets
	Tx      db.Transactor
	Outbox  *outbox.Writer
	Metrics *metrics.Registry
	Now     clock.Clock
}

// Recent implements the digital ticket's alert reader.
func (s *Service) Recent(ctx context.Context, ticketID string) ([]queuesapp.Alert, error) {
	items, err := s.Repo.Recent(ctx, ticketID, 5)
	output := make([]queuesapp.Alert, len(items))
	for index, item := range items {
		output[index] = queuesapp.Alert{ID: item.ID, Kind: string(item.Kind), OccurredAt: item.OccurredAt, BrowserIntentID: item.BrowserIntentID}
	}
	return output, err
}

func (s *Service) notify(ctx context.Context, ticket *queues.Ticket, notice notifications.Notice) error {
	if err := s.Repo.Insert(ctx, notice, notifications.InPage, notifications.Sent, s.Now()); err != nil {
		return fmt.Errorf("record in-page alert: %w", err)
	}
	if ticket.BrowserAlerts {
		if err := s.Repo.Insert(ctx, notice, notifications.Browser, notifications.Pending, s.Now()); err != nil {
			return fmt.Errorf("record browser alert: %w", err)
		}
	}
	return nil
}

// Consume runs inside the dispatch transaction after the queue change was
// already committed, so an alert failure can never undo queue state.
func (s *Service) Consume(ctx context.Context, event realtime.Pending) error {
	if kind, ok := notifications.KindFor(event.Type); ok && event.TicketID != "" {
		record, err := s.Queue.Record(ctx, event.TicketID)
		if err != nil {
			return err
		}
		if err := s.notify(ctx, &record.Ticket, notifications.Notice{TicketID: event.TicketID, Kind: kind, Source: event.ID, OccurredAt: event.OccurredAt}); err != nil {
			return err
		}
	}
	if !notifications.MovesQueue(event.Type) {
		return nil
	}
	for _, serviceID := range event.ServiceIDs {
		if err := s.nearTurns(ctx, event.LocationID, serviceID, event.ServiceDate); err != nil {
			return err
		}
	}
	return nil
}

// nearTurns alerts checked-in customers who crossed a threshold.
func (s *Service) nearTurns(ctx context.Context, locationID, serviceID, date string) error {
	ready, err := s.Queue.LockReady(ctx, serviceID, date, 6)
	if err != nil {
		return err
	}
	for ahead, ticket := range ready {
		threshold := queues.NearTurn(ahead, ticket.NearTurn)
		if threshold == 0 {
			continue
		}
		if err := s.Queue.SetNearTurn(ctx, ticket.ID, threshold); err != nil {
			return err
		}
		if err := s.notify(ctx, ticket, notifications.Notice{TicketID: ticket.ID, Kind: notifications.NearKind(threshold), Source: "threshold", OccurredAt: s.Now()}); err != nil {
			return err
		}
		if err := s.Outbox.Append(ctx, outbox.Event{Type: outbox.QueueNearTurn, TicketID: ticket.ID, LocationID: locationID, ServiceIDs: []string{serviceID}, ServiceDate: date}); err != nil {
			return err
		}
	}
	return nil
}

// SetPreference stores the per-ticket opt-in, which defaults to off.
func (s *Service) SetPreference(ctx context.Context, token string, enabled bool) error {
	id, err := s.Tickets.ResolveTicket(ctx, token)
	if err != nil {
		return err
	}
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		ticket, err := s.Queue.Lock(ctx, id)
		if err != nil {
			return err
		}
		if enabled && ticket.Status.Terminal() {
			return queues.ErrTicketFinished
		}
		return s.Queue.SetBrowserAlerts(ctx, id, enabled)
	})
}

var outcomes = map[string]notifications.Status{"DISPLAYED": notifications.Sent, "SUPPRESSED": notifications.Suppressed, "FAILED": notifications.Failed}

// Acknowledge records what the browser did with an intent. It proves nothing
// about whether the customer saw it and never affects the queue.
func (s *Service) Acknowledge(ctx context.Context, token, id, outcome string) error {
	status, ok := outcomes[outcome]
	if !ok {
		return fault.InvalidField("outcome", "Hasil notifikasi tidak dikenal.")
	}
	ticketID, err := s.Tickets.ResolveTicket(ctx, token)
	if err != nil {
		return err
	}
	changed, err := s.Repo.Resolve(ctx, ticketID, id, status, s.Now())
	if err == nil && changed {
		s.Metrics.Inc("antrein_notifications_total", "channel", string(notifications.Browser), "status", string(status))
	}
	return err
}

// ExpireIntents marks browser alerts that no open page picked up.
func (s *Service) ExpireIntents(ctx context.Context) (int, error) {
	now := s.Now()
	count, err := s.Repo.ExpirePending(ctx, now.Add(-notifications.IntentTTL), now)
	if count > 0 {
		s.Metrics.Add("antrein_notifications_total", float64(count), "channel", string(notifications.Browser), "status", string(notifications.Failed))
	}
	return int(count), err
}
