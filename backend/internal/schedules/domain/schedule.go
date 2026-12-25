// Package schedules resolves one service day from recurring hours and date
// exceptions using the location's IANA timezone, never server-local time.
package schedules

import (
	"context"
	"fmt"
	"time"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

const dateLayout = "2006-01-02"

// Clock is a local wall-clock time in minutes after midnight.
type Clock int

func ParseClock(value string) (Clock, bool) {
	parsed, err := time.Parse("15:04", value)
	if err != nil || parsed.Format("15:04") != value {
		return 0, false
	}
	return Clock(parsed.Hour()*60 + parsed.Minute()), true
}

func (c Clock) String() string { return fmt.Sprintf("%02d:%02d", int(c)/60, int(c)%60) }

// Weekly is one recurring opening window. Weekday follows ISO 8601.
type Weekly struct {
	Weekday  int
	Start    Clock
	End      Clock
	Capacity *int
}

// Kind classifies a date exception.
type Kind string

const (
	Closed             Kind = "CLOSED"
	RegistrationClosed Kind = "REGISTRATION_CLOSED"
	Override           Kind = "OVERRIDE"
)

// Exception changes one date without touching the recurring schedule.
type Exception struct {
	ID             string
	LocationID     string
	ServiceID      string // empty applies to the whole location
	ServiceName    string
	Date           string
	Kind           Kind
	Start          *Clock
	End            *Clock
	Capacity       *int
	Note           string
	CreatedBy      string
	CreatedByAdmin bool
	CreatedAt      time.Time
}

// Rules is the service configuration that affects a service day.
type Rules struct {
	ServiceID string
	Capacity  int
	Cutoff    time.Duration
	Horizon   int // number of bookable local dates including today
}

// Day is a fully resolved service day.
type Day struct {
	Date                 string
	Open                 bool
	StartAt              time.Time
	EndAt                time.Time
	RegistrationClosesAt time.Time
	RegistrationClosed   bool // closed by an exception, not by the clock
	Capacity             int
	Note                 string
}

// RegistrationOpen applies the cutoff boundary: at the exact cutoff instant
// registration is already closed.
func (d Day) RegistrationOpen(now time.Time) bool {
	return d.Open && !d.RegistrationClosed && now.Before(d.RegistrationClosesAt)
}

// Today returns the local calendar date at a location.
func Today(now time.Time, zone *time.Location) string { return now.In(zone).Format(dateLayout) }

// ValidDate reports whether value is a canonical calendar date.
func ValidDate(value string) bool {
	parsed, err := time.Parse(dateLayout, value)
	return err == nil && parsed.Format(dateLayout) == value
}

// AddDays moves a calendar date without involving any timezone.
func AddDays(date string, days int) string {
	parsed, err := time.Parse(dateLayout, date)
	if err != nil {
		return date
	}
	return parsed.AddDate(0, 0, days).Format(dateLayout)
}

// Dates lists the bookable local dates starting today.
func Dates(now time.Time, zone *time.Location, horizon int) []string {
	today := Today(now, zone)
	dates := make([]string, 0, horizon)
	for offset := range horizon {
		dates = append(dates, AddDays(today, offset))
	}
	return dates
}

func at(date string, clock Clock, zone *time.Location) time.Time {
	day, _ := time.Parse(dateLayout, date)
	return time.Date(day.Year(), day.Month(), day.Day(), int(clock)/60, int(clock)%60, 0, 0, zone).UTC()
}

// Resolve merges recurring hours with exceptions. Closures always win; a
// service-specific override wins over a location-wide one.
func Resolve(date string, zone *time.Location, rules Rules, weekly []Weekly, exceptions []Exception) Day {
	day := Day{Date: date, Capacity: rules.Capacity}
	parsed, err := time.Parse(dateLayout, date)
	if err != nil {
		return day
	}
	weekday := int(parsed.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	var start, end Clock
	for _, item := range weekly {
		if item.Weekday == weekday {
			day.Open, start, end = true, item.Start, item.End
			if item.Capacity != nil {
				day.Capacity = *item.Capacity
			}
		}
	}
	closed := false
	for _, specific := range []bool{false, true} {
		for _, exception := range exceptions {
			if exception.Date != date || (exception.ServiceID != "") != specific || (specific && exception.ServiceID != rules.ServiceID) {
				continue
			}
			if exception.Note != "" {
				day.Note = exception.Note
			}
			switch exception.Kind {
			case Closed:
				closed = true
			case RegistrationClosed:
				day.RegistrationClosed = true
			case Override:
				if exception.Start != nil && exception.End != nil {
					day.Open, start, end = true, *exception.Start, *exception.End
				}
				if exception.Capacity != nil {
					day.Capacity = *exception.Capacity
				}
			}
		}
	}
	if closed || !day.Open {
		day.Open = false
		return day
	}
	day.StartAt, day.EndAt = at(date, start, zone), at(date, end, zone)
	day.RegistrationClosesAt = day.EndAt.Add(-rules.Cutoff)
	return day
}

// Within reports whether next only tightens previous, which is the limit of a
// Supervisor's authority over one date.
func (d Day) Within(previous Day) bool {
	if !d.Open {
		return true
	}
	return previous.Open && !d.StartAt.Before(previous.StartAt) && !d.EndAt.After(previous.EndAt) && d.Capacity <= previous.Capacity &&
		(d.RegistrationClosed || !previous.RegistrationClosed)
}

var (
	ErrExceptionExists  = fault.Conflict("EXCEPTION_ALREADY_EXISTS", "Sudah ada pengecualian untuk tanggal dan cakupan ini. Hapus dahulu sebelum membuat yang baru.")
	ErrCapacityConsumed = fault.Conflict("CAPACITY_BELOW_CONSUMED", "Kapasitas tidak boleh lebih kecil dari jumlah tiket yang sudah terbit.")
	ErrOnlyTighten      = fault.New(fault.KindForbidden, "ONLY_TIGHTEN_ALLOWED", "Supervisor hanya dapat menutup atau mempersempit jadwal, bukan memperluasnya.")
	ErrPastDate         = fault.InvalidField("date", "Tanggal sudah lewat.")
)

// ValidateWeekly checks a replacement set of recurring windows.
func ValidateWeekly(weekly []Weekly) error {
	problems, seen := fault.Fields{}, map[int]bool{}
	for index, item := range weekly {
		path := fmt.Sprintf("days.%d", index)
		switch {
		case item.Weekday < 1 || item.Weekday > 7:
			problems.Add(path, "Hari tidak dikenal.")
		case seen[item.Weekday]:
			problems.Add(path, "Setiap hari hanya boleh memiliki satu jam layanan.")
		case item.End <= item.Start:
			problems.Add(path, "Jam selesai harus setelah jam mulai.")
		case item.Capacity != nil && (*item.Capacity < 1 || *item.Capacity > 100_000):
			problems.Add(path, "Kapasitas harus 1 sampai 100000 tiket.")
		}
		seen[item.Weekday] = true
	}
	return problems.Err()
}

// Validate checks an exception independently of existing schedules.
func (e Exception) Validate() error {
	problems := fault.Fields{}
	if !ValidDate(e.Date) {
		problems.Add("date", "Tanggal tidak valid.")
	}
	if len([]rune(e.Note)) > 120 {
		problems.Add("publicNote", "Keterangan maksimal 120 karakter.")
	}
	if (e.Start == nil) != (e.End == nil) || (e.Start != nil && *e.End <= *e.Start) {
		problems.Add("endTime", "Jam selesai harus setelah jam mulai.")
	}
	if e.Capacity != nil && (*e.Capacity < 1 || *e.Capacity > 100_000) {
		problems.Add("capacity", "Kapasitas harus 1 sampai 100000 tiket.")
	}
	switch e.Kind {
	case Closed, RegistrationClosed:
		if e.Start != nil || e.Capacity != nil {
			problems.Add("kind", "Penutupan tidak memerlukan jam atau kapasitas.")
		}
	case Override:
		if e.Start == nil && e.Capacity == nil {
			problems.Add("kind", "Isi jam layanan atau kapasitas khusus.")
		}
	default:
		problems.Add("kind", "Jenis pengecualian tidak dikenal.")
	}
	return problems.Err()
}

// Repository persists recurring hours and date exceptions. Callers serialize
// changes with bookings by locking the affected service rows first.
type Repository interface {
	Weekly(ctx context.Context, serviceIDs []string) (map[string][]Weekly, error)
	ReplaceWeekly(ctx context.Context, serviceID string, weekly []Weekly, now time.Time) error
	Exceptions(ctx context.Context, locationID, from, to string) ([]Exception, error)
	ExceptionByID(ctx context.Context, id string) (Exception, error)
	InsertException(ctx context.Context, exception Exception) error
	DeactivateException(ctx context.Context, id string, now time.Time) error
	Consumed(ctx context.Context, serviceIDs []string, from string) (map[string]map[string]int, error)
	ActiveTickets(ctx context.Context, serviceIDs []string, date string) (int, error)
}
