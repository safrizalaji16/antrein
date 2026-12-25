package queues

import (
	"context"
	"time"
)

// Draft is a ticket ready to be inserted with its protected columns. The raw
// public token and plaintext identity never reach the repository.
type Draft struct {
	Ticket         *Ticket
	TokenDigest    []byte
	NameSealed     []byte
	PhoneSealed    []byte
	PhoneDigest    []byte
	NameDigests    [][]byte
	FieldsSealed   []byte
	ConsentVersion string
}

// Record is the joined read model of one ticket.
type Record struct {
	Ticket
	LocationCode   string
	LocationName   string
	Address        string
	Timezone       string
	Contact        string
	Arrival        string
	ServiceName    string
	ServiceCode    string
	Requirements   string
	CounterNumber  int
	CounterName    string
	OfficerID      string
	LastCallID     string
	LastCallNumber int
	NameSealed     []byte
	PhoneSealed    []byte
	FieldsSealed   []byte
	NoteSealed     []byte
}

// Event is one immutable history row.
type Event struct {
	TicketID  string
	Type      EventType
	Previous  Status // empty when the ticket is created
	Next      Status
	ActorType string
	ActorID   string
	Reason    string
	CounterID string
	At        time.Time
}

// History is an event as shown to authorized staff.
type History struct {
	Type      EventType
	Previous  Status
	Next      Status
	ActorType string
	ActorName string
	Reason    string
	Counter   int
	At        time.Time
}

// ServiceLoad is Load plus the median inputs it was derived from.
type ServiceLoad struct {
	Load
	Consumed     int
	Median       time.Duration
	Sample       int
	OldestWaitAt *time.Time // earliest check-in still waiting
}

// CalledNumber is privacy-safe display data.
type CalledNumber struct {
	CallID        string
	Number        string
	ServiceID     string
	ServiceName   string
	CounterNumber int
	CounterName   string
	Status        Status
	CallNumber    int
	At            time.Time
}

// Filter narrows the staff ticket list. Every search digest is exact match.
type Filter struct {
	LocationID  string
	Date        string
	ServiceID   string
	Statuses    []Status
	Number      string
	BookingCode string
	PhoneDigest []byte
	NameDigest  []byte
	Searching   bool
	AfterTime   time.Time
	AfterID     string
	Limit       int
}

// StatusCount groups tickets of one service day.
type StatusCount struct {
	ServiceID string
	Status    Status
	Count     int
}

// SessionSummary is an officer's own progress in one session.
type SessionSummary struct {
	Completed       int
	AverageDuration time.Duration
}

// Due identifies one ticket a scheduled job must evaluate.
type Due struct {
	TicketID  string
	ServiceID string
	Date      string
}

// ServiceDay identifies one service on one local date.
type ServiceDay struct {
	ServiceID  string
	LocationID string
	Date       string
	StartAt    time.Time
}

// Repository persists tickets. Methods that lock must run in a transaction.
type Repository interface {
	LockIdentity(ctx context.Context, locationID, date string, phoneDigest []byte) error
	ActiveServicesOf(ctx context.Context, locationID, date string, phoneDigest []byte) ([]string, error)
	LockDay(ctx context.Context, locationID, serviceID, date string, now time.Time) error
	Consumed(ctx context.Context, serviceID, date string) (int, error)
	NextSequence(ctx context.Context, serviceID, date string, now time.Time) (int, error)
	BookingCodeTaken(ctx context.Context, locationID, date, code string) (bool, error)
	Insert(ctx context.Context, draft Draft) error

	IDByToken(ctx context.Context, digest []byte, now time.Time) (string, error)
	Lock(ctx context.Context, id string) (*Ticket, error)
	ClaimNext(ctx context.Context, locationID, date string, serviceIDs []string) (*Ticket, error)
	Save(ctx context.Context, ticket *Ticket, previous Status, now time.Time) error
	SetNote(ctx context.Context, id string, sealed []byte) error
	SetToken(ctx context.Context, id string, digest []byte, now time.Time) error
	SetEstimate(ctx context.Context, id string, callAt time.Time) error
	SetNearTurn(ctx context.Context, id string, threshold int) error
	SetBrowserAlerts(ctx context.Context, id string, enabled bool) error
	AppendCall(ctx context.Context, ticket *Ticket, session Session, actorID string) error
	AppendEvent(ctx context.Context, event Event) error

	Record(ctx context.Context, id string) (Record, error)
	History(ctx context.Context, id string) ([]History, error)
	List(ctx context.Context, filter Filter) ([]Record, error)
	AtSession(ctx context.Context, sessionID string) ([]Record, error)
	Ahead(ctx context.Context, ticket *Ticket) (int, error)
	Loads(ctx context.Context, serviceIDs []string, date string, now time.Time) (map[string]ServiceLoad, error)
	CurrentNumbers(ctx context.Context, serviceID, date string, limit int) ([]CalledNumber, error)
	DisplayCalls(ctx context.Context, locationID, date string, limit int) (current, recent []CalledNumber, err error)
	Counts(ctx context.Context, locationID, date string) ([]StatusCount, error)
	SessionSummary(ctx context.Context, sessionID string) (SessionSummary, error)

	DeadlinesDue(ctx context.Context, now time.Time, limit int) ([]Due, error)
	RestoresDue(ctx context.Context, now time.Time, limit int) ([]Due, error)
	PendingDays(ctx context.Context, now time.Time) ([]ServiceDay, error)
	Waiting(ctx context.Context, serviceID, date string) ([]*Ticket, error)
	LockReady(ctx context.Context, serviceID, date string, limit int) ([]*Ticket, error)
	HadOpportunity(ctx context.Context, ticket *Ticket) (bool, error)
}
