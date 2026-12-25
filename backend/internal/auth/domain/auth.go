// Package auth defines internal identity, capabilities, scope, and the
// ADR-0003 session rules.
package auth

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

// Permission is a versioned capability code seeded by migration.
type Permission string

const (
	LocationsManage   Permission = "locations.manage"
	ServicesManage    Permission = "services.manage"
	SchedulesManage   Permission = "schedules.manage"
	SchedulesOverride Permission = "schedules.override"
	CountersManage    Permission = "counters.manage"
	CountersOperate   Permission = "counters.operate"
	QueuesRead        Permission = "queues.read"
	QueuesWalkIn      Permission = "queues.create_walkin"
	QueuesCheckIn     Permission = "queues.check_in"
	QueuesCall        Permission = "queues.call"
	QueuesSkip        Permission = "queues.skip"
	QueuesServe       Permission = "queues.serve"
	QueuesCancel      Permission = "queues.cancel"
	QueuesNoShow      Permission = "queues.no_show"
	QueuesRestore     Permission = "queues.restore"
	QueuesIntervene   Permission = "queues.intervene"
	QueuesReassign    Permission = "queues.reassign"
	QueuesRecover     Permission = "queues.recover"
	OperationsRead    Permission = "operations.read"
	ReportsRead       Permission = "reports.read"
	ReportsReadOwn    Permission = "reports.read_own"
	AuditRead         Permission = "audit_logs.read"
	UsersManage       Permission = "users.manage"
)

// Canonical role codes. ADMIN is the PRD Administrator with global scope.
const (
	RoleOfficer       = "OFFICER"
	RoleSupervisor    = "SUPERVISOR"
	RoleLocationAdmin = "LOCATION_ADMIN"
	RoleAdmin         = "ADMIN"
)

// Principal is an authenticated internal user with server-derived authority.
type Principal struct {
	UserID      string
	Name        string
	Login       string
	Role        string
	RoleName    string
	Global      bool
	Permissions []string
	LocationIDs []string
	FamilyID    string
	ExpiresAt   time.Time
}

func (p Principal) Can(permission Permission) bool {
	return slices.Contains(p.Permissions, string(permission))
}

func (p Principal) InLocation(locationID string) bool {
	return p.Global || slices.Contains(p.LocationIDs, locationID)
}

// Require checks a capability and, when locationID is set, location scope.
func (p Principal) Require(permission Permission, locationID string) error {
	if !p.Can(permission) || (locationID != "" && !p.InLocation(locationID)) {
		return fault.ErrForbidden
	}
	return nil
}

// RequireResource is Require for a resource the caller named directly. An
// out-of-scope resource is concealed as not found.
func (p Principal) RequireResource(permission Permission, locationID string) error {
	if !p.Can(permission) {
		return fault.ErrForbidden
	}
	if !p.InLocation(locationID) {
		return fault.ErrNotFound
	}
	return nil
}

// Scope returns nil for global access or the exact granted locations. An empty
// non-nil slice therefore matches nothing.
func (p Principal) Scope() []string {
	if p.Global {
		return nil
	}
	return append([]string{}, p.LocationIDs...)
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFrom returns the authenticated user, or a principal with no
// authority when middleware was not applied.
func PrincipalFrom(ctx context.Context) Principal {
	principal, _ := ctx.Value(principalKey{}).(Principal)
	return principal
}

var (
	ErrInvalidCredentials = fault.New(fault.KindUnauthorized, "INVALID_CREDENTIALS", "Nama pengguna atau kata sandi salah.")
	ErrCSRF               = fault.New(fault.KindForbidden, "CSRF_REJECTED", "Permintaan ditolak demi keamanan. Muat ulang halaman lalu coba lagi.")
)

// NormalizeLogin canonicalizes a login before lookup or storage.
func NormalizeLogin(login string) string { return strings.ToLower(strings.TrimSpace(login)) }

// ValidatePassword enforces length over composition rules (OWASP ASVS).
func ValidatePassword(password, login string) string {
	switch length := utf8.RuneCountInString(password); {
	case length < 12:
		return "Kata sandi minimal 12 karakter."
	case length > 128:
		return "Kata sandi maksimal 128 karakter."
	case login != "" && strings.Contains(strings.ToLower(password), login):
		return "Kata sandi tidak boleh memuat nama pengguna."
	}
	return ""
}

// Credential kinds.
const (
	KindAccess  = "ACCESS"
	KindRefresh = "REFRESH"
)

// Account is the stored credential record for one user.
type Account struct {
	ID           string
	PasswordHash string
	Active       bool
}

// Family groups every credential issued from one login.
type Family struct {
	ID        string
	UserID    string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Refresh is the locked state needed to rotate a refresh credential.
type Refresh struct {
	CredentialID    string
	Family          Family
	Consumed        bool
	Revoked         bool
	UserActive      bool
	CredentialUntil time.Time
}

// Repository persists sessions. Digests are the only credential form it sees.
type Repository interface {
	AccountByLogin(ctx context.Context, login string) (Account, error)
	AccountByID(ctx context.Context, userID string) (Account, error)
	SetPassword(ctx context.Context, userID, hash string, now time.Time) error
	TouchLogin(ctx context.Context, userID string, now time.Time) error
	CreateFamily(ctx context.Context, family Family) error
	AddCredential(ctx context.Context, id, familyID, kind string, digest []byte, issued, expires time.Time) error
	PrincipalByAccess(ctx context.Context, digest []byte, now time.Time) (Principal, error)
	FamilyByDigest(ctx context.Context, digest []byte) (Family, error)
	LockRefresh(ctx context.Context, digest []byte) (Refresh, error)
	ConsumeRefresh(ctx context.Context, credentialID string, now time.Time) error
	ExpireAccess(ctx context.Context, familyID string, now time.Time) error
	RevokeFamily(ctx context.Context, familyID, reason string, now time.Time) (bool, error)
	RevokeUser(ctx context.Context, userID, reason string, now time.Time) ([]string, error)
}
