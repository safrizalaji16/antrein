// Package counters models service counters and officer sessions.
package counters

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

const (
	Active   = "ACTIVE"
	Inactive = "INACTIVE"
	Closed   = "CLOSED"
)

// Counter is a physical desk that supports specific services.
type Counter struct {
	ID         string
	LocationID string
	Number     int
	Name       string
	Status     string
	ServiceIDs []string
	Session    *Session // the active session, when there is one
}

// Session binds one officer to one counter. A nil service filter means every
// service the counter supports.
type Session struct {
	ID            string
	CounterID     string
	CounterNumber int
	CounterName   string
	LocationID    string
	OfficerID     string
	OfficerName   string
	ServiceID     string // empty means all supported services
	ServiceIDs    []string
	Status        string
	OpenedAt      time.Time
	ClosedAt      *time.Time
	Busy          bool // a called or serving ticket is assigned
}

// Serves reports whether the session may take tickets of a service.
func (s Session) Serves(serviceID string) bool {
	return slices.Contains(s.ServiceIDs, serviceID) && (s.ServiceID == "" || s.ServiceID == serviceID)
}

// Eligible lists the services this session may call.
func (s Session) Eligible() []string {
	if s.ServiceID != "" {
		return []string{s.ServiceID}
	}
	return s.ServiceIDs
}

func (c Counter) Validate() error {
	problems := fault.Fields{}
	if c.Number < 1 || c.Number > 999 {
		problems.Add("number", "Nomor loket harus 1 sampai 999.")
	}
	if length := utf8.RuneCountInString(strings.TrimSpace(c.Name)); length < 1 || length > 60 {
		problems.Add("name", "Nama loket wajib diisi, maksimal 60 karakter.")
	}
	if c.Status != Active && c.Status != Inactive {
		problems.Add("status", "Status tidak dikenal.")
	}
	if len(c.ServiceIDs) == 0 {
		problems.Add("serviceIds", "Pilih minimal satu layanan.")
	}
	return problems.Err()
}

var (
	ErrNumberTaken       = &fault.Error{Kind: fault.KindConflict, Code: "COUNTER_NUMBER_ALREADY_EXISTS", Message: "Nomor loket sudah dipakai di lokasi ini.", Fields: map[string]string{"number": "Nomor loket sudah dipakai di lokasi ini."}}
	ErrSessionActive     = fault.Conflict("COUNTER_SESSION_ACTIVE", "Loket ini sedang dipakai petugas lain.")
	ErrOfficerBusy       = fault.Conflict("OFFICER_SESSION_ACTIVE", "Anda masih memiliki sesi loket yang aktif.")
	ErrCounterInactive   = fault.Conflict("COUNTER_NOT_AVAILABLE", "Loket ini tidak aktif.")
	ErrCounterInUse      = fault.Conflict("COUNTER_HAS_ACTIVE_SESSION", "Tutup sesi loket ini terlebih dahulu sebelum mengubahnya.")
	ErrHasActiveTicket   = fault.Conflict("COUNTER_HAS_ACTIVE_TICKET", "Selesaikan atau pindahkan tiket yang sedang ditangani sebelum menutup loket.")
	ErrNoSession         = fault.Conflict("COUNTER_SESSION_REQUIRED", "Buka sesi loket terlebih dahulu.")
	ErrServiceNotOffered = fault.InvalidField("serviceId", "Layanan ini tidak dilayani di loket tersebut.")
)

// Repository persists counters and sessions.
type Repository interface {
	List(ctx context.Context, scope []string, locationID string) ([]Counter, error)
	Lock(ctx context.Context, id string) (Counter, error)
	Insert(ctx context.Context, counter Counter, now time.Time) error
	Update(ctx context.Context, counter Counter, now time.Time) error
	AddService(ctx context.Context, counter Counter, serviceID string) error
	RemoveService(ctx context.Context, counterID, serviceID string) error
	InsertSession(ctx context.Context, session Session) error
	LockSession(ctx context.Context, id string) (Session, error)
	ActiveSessionOf(ctx context.Context, officerID string) (Session, error)
	LockActiveSessionOf(ctx context.Context, officerID string) (Session, error)
	CloseSession(ctx context.Context, id string, now time.Time) error
}
