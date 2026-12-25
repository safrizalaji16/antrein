// Package locations models service locations and their public information.
package locations

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

const (
	Active   = "ACTIVE"
	Inactive = "INACTIVE"
)

var codePattern = regexp.MustCompile(`^[A-Z0-9]{2,12}$`)

// Location is one physical service point. Its timezone defines service dates.
type Location struct {
	ID                  string
	Code                string
	Name                string
	Address             string
	Timezone            string
	Contact             string
	ArrivalInstructions string
	AllowMultiService   bool
	DisplayRecentLimit  int
	Status              string
}

// Zone loads the validated IANA timezone.
func (l Location) Zone() (*time.Location, error) { return time.LoadLocation(l.Timezone) }

// Normalize trims text and canonicalizes the code.
func (l Location) Normalize() Location {
	l.Code = strings.ToUpper(strings.TrimSpace(l.Code))
	for _, field := range []*string{&l.Name, &l.Address, &l.Timezone, &l.Contact, &l.ArrivalInstructions} {
		*field = strings.TrimSpace(*field)
	}
	return l
}

func (l Location) Validate() error {
	problems := fault.Fields{}
	if !codePattern.MatchString(l.Code) {
		problems.Add("code", "Gunakan 2 sampai 12 huruf kapital atau angka.")
	}
	if length := utf8.RuneCountInString(l.Name); length < 1 || length > 120 {
		problems.Add("name", "Nama wajib diisi, maksimal 120 karakter.")
	}
	if utf8.RuneCountInString(l.Address) > 300 {
		problems.Add("address", "Alamat maksimal 300 karakter.")
	}
	if utf8.RuneCountInString(l.Contact) > 120 {
		problems.Add("contact", "Kontak maksimal 120 karakter.")
	}
	if utf8.RuneCountInString(l.ArrivalInstructions) > 500 {
		problems.Add("arrivalInstructions", "Petunjuk kedatangan maksimal 500 karakter.")
	}
	if _, err := time.LoadLocation(l.Timezone); err != nil || !strings.Contains(l.Timezone, "/") {
		problems.Add("timezone", "Gunakan zona waktu IANA, misalnya Asia/Jakarta.")
	}
	if l.DisplayRecentLimit < 1 || l.DisplayRecentLimit > 20 {
		problems.Add("displayRecentLimit", "Jumlah riwayat panggilan harus 1 sampai 20.")
	}
	if l.Status != Active && l.Status != Inactive {
		problems.Add("status", "Status tidak dikenal.")
	}
	return problems.Err()
}

var (
	ErrCodeTaken      = &fault.Error{Kind: fault.KindConflict, Code: "LOCATION_CODE_ALREADY_EXISTS", Message: "Kode lokasi sudah dipakai.", Fields: map[string]string{"code": "Kode lokasi sudah dipakai."}}
	ErrTimezoneLocked = fault.Conflict("TIMEZONE_LOCKED", "Zona waktu tidak dapat diubah selama masih ada tiket aktif.")
	ErrUnavailable    = fault.New(fault.KindNotFound, "LOCATION_NOT_AVAILABLE", "Lokasi tidak ditemukan atau sedang tidak menerima antrean.")
)

// Repository persists locations. A nil scope means every location.
type Repository interface {
	List(ctx context.Context, scope []string) ([]Location, error)
	ListActive(ctx context.Context) ([]Location, error)
	Get(ctx context.Context, id string) (Location, error)
	ByCode(ctx context.Context, code string) (Location, error)
	Share(ctx context.Context, id string) (Location, error)
	Lock(ctx context.Context, id string) (Location, error)
	Insert(ctx context.Context, location Location, now time.Time) error
	Update(ctx context.Context, location Location, now time.Time) error
	HasActiveTickets(ctx context.Context, id string) (bool, error)
}
