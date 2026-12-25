// Package realtime defines ADR-0004 notification hints. A hint says that
// something changed; PostgreSQL-backed REST reads say what.
package realtime

import (
	"context"
	"time"
)

const (
	ReplayWindow = 15 * time.Minute
	ReplayLimit  = 500
	QueueDepth   = 32
	// StallAfter is how late hints may be before streams stop pretending to be
	// live. It leaves clients time to read over REST within five seconds.
	StallAfter = 2 * time.Second
)

// Scope strings are server-derived; a client can never choose one.
func ServiceDayScope(serviceID, date string) string { return "service-day:" + serviceID + ":" + date }
func LocationScope(locationID string) string        { return "location:" + locationID }
func DisplayScope(locationID string) string         { return "display:" + locationID }

// Hint is one persisted, privacy-safe message.
type Hint struct {
	Seq        int64
	EventID    string
	Scope      string
	Version    int64
	Event      string
	OccurredAt time.Time
}

// Pending is one claimed outbox event.
type Pending struct {
	ID          string
	Type        string
	TicketID    string
	LocationID  string
	ServiceIDs  []string
	ServiceDate string
	OccurredAt  time.Time
	Attempts    int
	Malformed   error // the payload could not be read; the event fails alone
}

// Route is one hint an outbox event fans out to.
type Route struct {
	Scope string
	Event string
}

// Browser-facing event families.
const (
	QueueUpdated    = "queue.updated"
	LocationUpdated = "location.updated"
	DisplayUpdated  = "display.updated"
	ServiceUpdated  = "service.updated"
	CounterUpdated  = "counter.updated"
)

// displayTypes are the only events that can change a public board.
var displayTypes = map[string]bool{
	"queue.called": true, "queue.recalled": true, "queue.serving": true, "queue.completed": true, "queue.skipped": true,
	"queue.no_show": true, "queue.reassigned": true, "location.updated": true, "counter.updated": true,
}

func family(eventType string) string {
	switch {
	case eventType == "location.updated":
		return LocationUpdated
	case len(eventType) > 8 && eventType[:8] == "service.":
		return ServiceUpdated
	case len(eventType) > 8 && eventType[:8] == "counter.":
		return CounterUpdated
	}
	return QueueUpdated
}

// Routes maps an outbox event to browser scopes. dates lists open service days
// for events that are not tied to a single date.
func Routes(event Pending, dates []string) []Route {
	name := family(event.Type)
	routes := []Route{{Scope: LocationScope(event.LocationID), Event: name}}
	if displayTypes[event.Type] {
		routes = append(routes, Route{Scope: DisplayScope(event.LocationID), Event: DisplayUpdated})
	}
	if event.ServiceDate != "" {
		dates = []string{event.ServiceDate}
	}
	for _, serviceID := range event.ServiceIDs {
		for _, date := range dates {
			routes = append(routes, Route{Scope: ServiceDayScope(serviceID, date), Event: name})
		}
	}
	return routes
}

// Repository persists hint history and consumes the outbox.
type Repository interface {
	ClaimPending(ctx context.Context, now time.Time, limit int) ([]Pending, error)
	OpenDates(ctx context.Context, serviceIDs []string) (map[string][]string, error)
	Append(ctx context.Context, outboxID string, route Route, occurredAt, now time.Time) error
	MarkPublished(ctx context.Context, id string, now time.Time) error
	MarkFailed(ctx context.Context, id, reason string, next time.Time, dead *time.Time) error
	Lag(ctx context.Context, now time.Time) (pending int, oldest time.Duration, dead int, err error)

	// Stalled reports that an event due before the given time is still waiting.
	Stalled(ctx context.Context, before time.Time) (bool, error)
	Watermark(ctx context.Context) (int64, error)
	After(ctx context.Context, seq int64, limit int) ([]Hint, error)
	Cursor(ctx context.Context, eventID, scope string, since time.Time) (seq int64, found bool, err error)
	Replay(ctx context.Context, scope string, after, until int64, limit int) ([]Hint, error)
	ScopeVersion(ctx context.Context, scope string) (int64, error)
}
