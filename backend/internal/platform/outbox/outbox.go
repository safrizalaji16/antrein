// Package outbox writes durable domain events in the caller's transaction.
// The versioned catalog below is the only event vocabulary. Payloads carry
// routing identifiers only: customer data and capabilities are prohibited.
package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
)

// Type is a stable event name.
type Type string

// Version is the envelope version for every current event type.
const Version = 1

const (
	QueueCreated          Type = "queue.created"
	QueueCheckedIn        Type = "queue.checked_in"
	QueueNearTurn         Type = "queue.near_turn"
	QueueCalled           Type = "queue.called"
	QueueRecalled         Type = "queue.recalled"
	QueueServing          Type = "queue.serving"
	QueueCompleted        Type = "queue.completed"
	QueueCancelled        Type = "queue.cancelled"
	QueueSkipped          Type = "queue.skipped"
	QueueNoShow           Type = "queue.no_show"
	QueueExpired          Type = "queue.expired"
	QueueReassigned       Type = "queue.reassigned"
	QueueDeadlineExtended Type = "queue.deadline_extended"
	CounterOpened         Type = "counter.opened"
	CounterClosed         Type = "counter.closed"
	CounterUpdated        Type = "counter.updated"
	ServiceUpdated        Type = "service.updated"
	ServiceClosed         Type = "service.closed"
	LocationUpdated       Type = "location.updated"
)

// Event describes one committed change.
type Event struct {
	Type        Type
	TicketID    string // empty for non-ticket events
	LocationID  string
	ServiceIDs  []string
	ServiceDate string // YYYY-MM-DD; empty means every open service day
}

// Payload is the persisted routing data.
type Payload struct {
	ServiceIDs  []string `json:"serviceIds,omitempty"`
	ServiceDate string   `json:"serviceDate,omitempty"`
}

// Writer appends events.
type Writer struct {
	DB  *db.DB
	Now clock.Clock
}

func (w *Writer) Append(ctx context.Context, event Event) error {
	payload, err := json.Marshal(Payload{ServiceIDs: event.ServiceIDs, ServiceDate: event.ServiceDate})
	if err != nil {
		return fmt.Errorf("encode %s: %w", event.Type, err)
	}
	var ticket any
	if event.TicketID != "" {
		ticket = event.TicketID
	}
	now := w.Now()
	if _, err := w.DB.Q(ctx).Exec(ctx, `
		INSERT INTO outbox_events (id, event_type, event_version, ticket_id, location_id, payload, occurred_at, next_attempt_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)`,
		ids.New(), string(event.Type), Version, ticket, event.LocationID, payload, now); err != nil {
		return fmt.Errorf("append %s: %w", event.Type, err)
	}
	return nil
}
