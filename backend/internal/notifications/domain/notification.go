// Package notifications models CHANNEL_POLICY_V1 alerts. Alerts never carry a
// queue number, name, or ticket capability, and never change queue state.
package notifications

import (
	"context"
	"fmt"
	"time"
)

// PolicyVersion identifies the approved channel policy.
const PolicyVersion = "CHANNEL_POLICY_V1"

type Channel string

const (
	InPage  Channel = "IN_PAGE"
	Browser Channel = "BROWSER"
)

type Kind string

const (
	NearFive  Kind = "NEAR_TURN_FIVE"
	NearTwo   Kind = "NEAR_TURN_TWO"
	Called    Kind = "CALLED"
	Skipped   Kind = "SKIPPED"
	Cancelled Kind = "CANCELLED"
	Completed Kind = "COMPLETED"
)

type Status string

const (
	Pending    Status = "PENDING"
	Sent       Status = "SENT"
	Suppressed Status = "SUPPRESSED" // the page was visible, so no OS alert was needed
	Failed     Status = "FAILED_FINAL"
)

// IntentTTL is how long a browser intent may wait for an open page before it
// is recorded as undelivered.
const IntentTTL = 5 * time.Minute

// KindFor maps status-changing queue events to alerts.
func KindFor(eventType string) (Kind, bool) {
	kind, ok := map[string]Kind{"queue.called": Called, "queue.recalled": Called, "queue.skipped": Skipped, "queue.cancelled": Cancelled, "queue.completed": Completed}[eventType]
	return kind, ok
}

// MovesQueue reports events after which someone may be near their turn.
func MovesQueue(eventType string) bool {
	switch eventType {
	case "queue.checked_in", "queue.called", "queue.cancelled":
		return true
	}
	return false
}

// NearKind names a crossed threshold.
func NearKind(threshold int) Kind {
	if threshold <= 2 {
		return NearTwo
	}
	return NearFive
}

// Notice is one alert before it is fanned out to channels.
type Notice struct {
	TicketID   string
	Kind       Kind
	Source     string // event ID or threshold; makes replays idempotent
	OccurredAt time.Time
}

// DedupeKey is stable across replays, restores, and refreshes.
func (n Notice) DedupeKey(channel Channel) string {
	return fmt.Sprintf("%s:%s:%s:%s:%s", PolicyVersion, n.TicketID, channel, n.Kind, n.Source)
}

// Item is one recent alert.
type Item struct {
	ID              string
	Kind            Kind
	OccurredAt      time.Time
	BrowserIntentID *string
}

// Repository persists alerts.
type Repository interface {
	Insert(ctx context.Context, notice Notice, channel Channel, status Status, now time.Time) error
	Recent(ctx context.Context, ticketID string, limit int) ([]Item, error)
	Resolve(ctx context.Context, ticketID, id string, status Status, now time.Time) (bool, error)
	ExpirePending(ctx context.Context, before, now time.Time) (int64, error)
}
