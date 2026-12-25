// Package services models bookable services, their capacity and timing policy
// inside approved bounds, and structured registration fields.
package services

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
)

const (
	Active   = "ACTIVE"
	Inactive = "INACTIVE"
)

// Service is the current configuration. Issued tickets keep their own snapshot.
type Service struct {
	ID                 string
	LocationID         string
	Code               string
	Prefix             string
	Name               string
	Description        string
	Requirements       string
	DurationMinutes    int
	Capacity           int
	HorizonDays        int
	CutoffMinutes      int
	OpensBeforeMinutes int
	ToleranceMinutes   int
	Fields             []Field
	Status             string
	ActiveTickets      int
}

// FieldType is deliberately structured: PRIVACY_POLICY_V1 forbids free text
// because it invites unnecessary personal data.
type FieldType string

const (
	Select  FieldType = "SELECT"
	Number  FieldType = "NUMBER"
	Boolean FieldType = "BOOLEAN"
)

// Field is one additional registration question with a declared purpose.
type Field struct {
	Key      string    `json:"key"`
	Label    string    `json:"label"`
	Type     FieldType `json:"type"`
	Required bool      `json:"required"`
	Options  []string  `json:"options,omitempty"`
	Min      *int      `json:"min,omitempty"`
	Max      *int      `json:"max,omitempty"`
	Purpose  string    `json:"purpose"`
}

const maxFields = 6

var (
	codePattern   = regexp.MustCompile(`^[A-Z0-9]{2,12}$`)
	prefixPattern = regexp.MustCompile(`^[A-Z][A-Z0-9]{0,3}$`)
	keyPattern    = regexp.MustCompile(`^[a-z][a-zA-Z0-9]{0,39}$`)
)

func (s Service) Normalize() Service {
	s.Code, s.Prefix = strings.ToUpper(strings.TrimSpace(s.Code)), strings.ToUpper(strings.TrimSpace(s.Prefix))
	s.Name, s.Description, s.Requirements = strings.TrimSpace(s.Name), strings.TrimSpace(s.Description), strings.TrimSpace(s.Requirements)
	s.Fields = slices.Clone(s.Fields)
	for index := range s.Fields {
		field := &s.Fields[index]
		field.Label, field.Purpose = strings.TrimSpace(field.Label), strings.TrimSpace(field.Purpose)
		if field.Type != Select {
			field.Options = nil
		}
		if field.Type != Number {
			field.Min, field.Max = nil, nil
		}
		for option := range field.Options {
			field.Options[option] = strings.TrimSpace(field.Options[option])
		}
	}
	return s
}

func (s Service) Validate() error {
	problems := fault.Fields{}
	between := func(field string, value, minimum, maximum int, unit string) {
		if value < minimum || value > maximum {
			problems.Add(field, fmt.Sprintf("Isi antara %d dan %d %s.", minimum, maximum, unit))
		}
	}
	if !codePattern.MatchString(s.Code) {
		problems.Add("code", "Gunakan 2 sampai 12 huruf kapital atau angka.")
	}
	if !prefixPattern.MatchString(s.Prefix) {
		problems.Add("prefix", "Gunakan 1 sampai 4 huruf kapital atau angka, diawali huruf.")
	}
	if length := utf8.RuneCountInString(s.Name); length < 1 || length > 120 {
		problems.Add("name", "Nama wajib diisi, maksimal 120 karakter.")
	}
	if utf8.RuneCountInString(s.Description) > 300 {
		problems.Add("description", "Deskripsi maksimal 300 karakter.")
	}
	if utf8.RuneCountInString(s.Requirements) > 500 {
		problems.Add("requirements", "Persyaratan maksimal 500 karakter.")
	}
	between("expectedDurationMinutes", s.DurationMinutes, 1, 480, "menit")
	between("dailyCapacity", s.Capacity, 1, 100_000, "tiket")
	between("bookingHorizonDays", s.HorizonDays, 0, 30, "hari")
	between("registrationCutoffMinutes", s.CutoffMinutes, 0, 240, "menit")
	between("checkInOpensBeforeMinutes", s.OpensBeforeMinutes, 0, 1440, "menit")
	between("arrivalToleranceMinutes", s.ToleranceMinutes, 0, 1440, "menit")
	if s.Status != Active && s.Status != Inactive {
		problems.Add("status", "Status tidak dikenal.")
	}
	if len(s.Fields) > maxFields {
		problems.Add("fields", fmt.Sprintf("Maksimal %d pertanyaan tambahan.", maxFields))
	}
	seen := map[string]bool{}
	for index, field := range s.Fields {
		if problem := field.validate(); problem != "" {
			problems.Add(fmt.Sprintf("fields.%d", index), problem)
		}
		if seen[field.Key] {
			problems.Add(fmt.Sprintf("fields.%d", index), "Kunci pertanyaan harus unik.")
		}
		seen[field.Key] = true
	}
	return problems.Err()
}

func (f Field) validate() string {
	switch length := utf8.RuneCountInString(f.Label); {
	case !keyPattern.MatchString(f.Key):
		return "Kunci harus camelCase, maksimal 40 karakter."
	case length < 1 || length > 80:
		return "Label wajib diisi, maksimal 80 karakter."
	case utf8.RuneCountInString(f.Purpose) < 5 || utf8.RuneCountInString(f.Purpose) > 160:
		return "Jelaskan tujuan pengumpulan data (5 sampai 160 karakter)."
	}
	switch f.Type {
	case Boolean:
	case Number:
		if f.Min == nil || f.Max == nil || *f.Min > *f.Max || *f.Min < -1_000_000 || *f.Max > 1_000_000 {
			return "Isi batas minimum dan maksimum yang benar."
		}
	case Select:
		if len(f.Options) < 2 || len(f.Options) > 20 {
			return "Sediakan 2 sampai 20 pilihan."
		}
		for index, option := range f.Options {
			if option == "" || utf8.RuneCountInString(option) > 60 || slices.Contains(f.Options[:index], option) {
				return "Setiap pilihan harus unik dan maksimal 60 karakter."
			}
		}
	default:
		return "Jenis pertanyaan tidak didukung."
	}
	return ""
}

// Answers validates submitted values and returns only declared fields.
func (s Service) Answers(input map[string]any) (map[string]any, error) {
	problems, output := fault.Fields{}, map[string]any{}
	for _, field := range s.Fields {
		value, present := input[field.Key]
		path := "fields." + field.Key
		if !present || value == nil || value == "" {
			if field.Required {
				problems.Add(path, field.Label+" wajib diisi.")
			}
			continue
		}
		switch field.Type {
		case Select:
			if text, ok := value.(string); !ok || !slices.Contains(field.Options, text) {
				problems.Add(path, "Pilih salah satu opsi yang tersedia.")
				continue
			}
		case Number:
			number, ok := value.(float64)
			if !ok || number != math.Trunc(number) || number < float64(*field.Min) || number > float64(*field.Max) {
				problems.Add(path, fmt.Sprintf("Isi angka bulat antara %d dan %d.", *field.Min, *field.Max))
				continue
			}
		case Boolean:
			if _, ok := value.(bool); !ok {
				problems.Add(path, "Jawaban harus ya atau tidak.")
				continue
			}
		}
		output[field.Key] = value
	}
	for key := range input {
		if !slices.ContainsFunc(s.Fields, func(field Field) bool { return field.Key == key }) {
			problems.Add("fields."+key, "Data ini tidak diperlukan untuk layanan yang dipilih.")
		}
	}
	return output, problems.Err()
}

// Rules is the schedule-relevant part of the configuration.
func (s Service) Rules() schedules.Rules {
	return schedules.Rules{ServiceID: s.ID, Capacity: s.Capacity, Cutoff: time.Duration(s.CutoffMinutes) * time.Minute, Horizon: s.HorizonDays}
}

var (
	ErrCodeTaken   = &fault.Error{Kind: fault.KindConflict, Code: "SERVICE_CODE_ALREADY_EXISTS", Message: "Kode layanan sudah dipakai di lokasi ini.", Fields: map[string]string{"code": "Kode layanan sudah dipakai di lokasi ini."}}
	ErrPrefixTaken = &fault.Error{Kind: fault.KindConflict, Code: "SERVICE_PREFIX_ALREADY_EXISTS", Message: "Awalan nomor sudah dipakai di lokasi ini.", Fields: map[string]string{"prefix": "Awalan nomor sudah dipakai di lokasi ini."}}
	ErrPrefixInUse = &fault.Error{Kind: fault.KindConflict, Code: "SERVICE_PREFIX_IN_USE", Message: "Awalan nomor tidak dapat diubah selama masih ada tiket aktif.", Fields: map[string]string{"prefix": "Masih dipakai oleh tiket aktif."}}
	ErrUnavailable = fault.Conflict("SERVICE_NOT_AVAILABLE", "Layanan sedang tidak menerima pendaftaran.")
)

// Repository persists services. Share blocks concurrent configuration changes
// while a booking is evaluated; Lock is taken by those changes.
type Repository interface {
	List(ctx context.Context, scope []string, locationID string) ([]Service, error)
	ActiveAt(ctx context.Context, locationID string) ([]Service, error)
	Get(ctx context.Context, id string) (Service, error)
	Share(ctx context.Context, id string) (Service, error)
	Lock(ctx context.Context, id string) (Service, error)
	LockAll(ctx context.Context, locationID string) ([]Service, error)
	Insert(ctx context.Context, service Service, now time.Time) error
	Update(ctx context.Context, service Service, now time.Time) error
}
