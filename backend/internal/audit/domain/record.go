package audit

import (
	"context"
	"time"
)

// Record is one immutable, already-redacted audit row.
type Record struct {
	ID            string
	Action        Action
	Entity        EntityType
	EntityID      string
	ActorType     ActorType
	ActorID       string
	ActorName     string // read model only; never persisted
	SystemActor   string
	PolicyVersion string
	LocationID    string
	Reason        string
	Before        map[string]any
	After         map[string]any
	RequestID     string
	IPAddress     string
	UserAgent     string
	OccurredAt    time.Time
}

// Filter selects audit rows inside an authorized scope.
type Filter struct {
	Locations  []string // nil means global scope
	LocationID string
	Action     string
	EntityType string
	ActorID    string
	From, To   time.Time
	BeforeTime time.Time // keyset cursor
	BeforeID   string
	Limit      int
}

// Repository appends and reads audit rows. It deliberately has no update.
type Repository interface {
	Insert(ctx context.Context, record Record) error
	Search(ctx context.Context, filter Filter) ([]Record, error)
}
