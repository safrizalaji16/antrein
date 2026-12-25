// Package users models internal accounts, their role, and location grants.
package users

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

const (
	Active   = "ACTIVE"
	Inactive = "INACTIVE"
)

var loginPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._@-]{2,119}$`)

// User is an internal account without credential material.
type User struct {
	ID          string
	Name        string
	Login       string
	Role        string
	RoleName    string
	RoleID      string
	GlobalScope bool
	Status      string
	LocationIDs []string
	LastLoginAt *time.Time
	CreatedAt   time.Time
}

// Role is a seeded role with its capabilities.
type Role struct {
	ID          string
	Code        string
	Name        string
	GlobalScope bool
	Permissions []string
}

// Validate checks fields and the role/location relationship.
func (u User) Validate() error {
	problems := fault.Fields{}
	if length := utf8.RuneCountInString(strings.TrimSpace(u.Name)); length < 1 || length > 120 {
		problems.Add("name", "Nama wajib diisi, maksimal 120 karakter.")
	}
	if !loginPattern.MatchString(u.Login) {
		problems.Add("login", "Gunakan 3 sampai 120 huruf kecil, angka, titik, strip, atau @.")
	}
	if u.Status != Active && u.Status != Inactive {
		problems.Add("status", "Status tidak dikenal.")
	}
	if u.GlobalScope && len(u.LocationIDs) > 0 {
		problems.Add("locationIds", "Administrator berlaku untuk semua lokasi, jadi tidak perlu memilih lokasi.")
	}
	if !u.GlobalScope && len(u.LocationIDs) == 0 {
		problems.Add("locationIds", "Pilih minimal satu lokasi.")
	}
	return problems.Err()
}

// Difference returns grants present in next but not in previous.
func Difference(next, previous []string) []string {
	var added []string
	for _, id := range next {
		if !slices.Contains(previous, id) {
			added = append(added, id)
		}
	}
	return added
}

var (
	ErrLoginTaken    = &fault.Error{Kind: fault.KindConflict, Code: "LOGIN_ALREADY_EXISTS", Message: "Nama pengguna sudah dipakai.", Fields: map[string]string{"login": "Nama pengguna sudah dipakai."}}
	ErrSelfChange    = fault.Conflict("CANNOT_CHANGE_OWN_ACCESS", "Anda tidak dapat mengubah peran, lokasi, atau status akun sendiri.")
	ErrLastAdmin     = fault.Conflict("LAST_ADMINISTRATOR", "Harus ada minimal satu Administrator aktif.")
	ErrActiveSession = fault.Conflict("USER_HAS_ACTIVE_SESSION", "Tutup sesi loket pengguna ini terlebih dahulu.")
)

// Repository persists accounts.
type Repository interface {
	List(ctx context.Context, scope []string) ([]User, error)
	Lock(ctx context.Context, id string) (User, error)
	Insert(ctx context.Context, user User, passwordHash string) error
	Update(ctx context.Context, user User, now time.Time) error
	SetPassword(ctx context.Context, id, hash string, now time.Time) error
	GrantLocation(ctx context.Context, userID, locationID string) error
	RevokeLocation(ctx context.Context, userID, locationID string) error
	Roles(ctx context.Context) ([]Role, error)
	HasActiveCounterSession(ctx context.Context, userID string) (bool, error)
	OtherActiveAdmins(ctx context.Context, userID string) (int, error)
}
