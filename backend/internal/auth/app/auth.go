// Package app implements login, opaque session rotation, revocation, and CSRF
// context exactly as decided by ADR-0003.
package app

import (
	"context"
	"crypto/subtle"
	"errors"
	"strconv"
	"strings"
	"time"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ratelimit"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
	"github.com/safrizalaji16/antrein/backend/internal/platform/secure"
)

// PreAuthTTL bounds the login CSRF context.
const PreAuthTTL = 10 * time.Minute

var (
	loginPerAccount = ratelimit.Rule{Limit: 5, Window: time.Minute}
	loginPerAddress = ratelimit.Rule{Limit: 30, Window: time.Minute}

	// dummyHash keeps unknown-account logins as slow as real ones.
	dummyHash = secure.HashPassword("antrein-unknown-account")
)

// Lifetimes are validated upper bounds from configuration.
type Lifetimes struct {
	Access      time.Duration
	RefreshIdle time.Duration
	Absolute    time.Duration
}

// Service is the single authentication authority.
type Service struct {
	Repo      auth.Repository
	Tx        db.Transactor
	Audit     *auditapp.Service
	Pepper    *secure.Digest
	CSRF      *secure.Digest
	Limiter   *ratelimit.Limiter // nil disables limits in tests
	Metrics   *metrics.Registry
	Now       clock.Clock
	Lifetimes Lifetimes
}

// Session is a freshly issued credential pair. Raw values go only to cookies.
type Session struct {
	FamilyID      string
	Access        string
	Refresh       string
	AccessMaxAge  time.Duration
	RefreshMaxAge time.Duration
	FamilyMaxAge  time.Duration
}

func (s *Service) Login(ctx context.Context, login, password string) (Session, error) {
	login = auth.NormalizeLogin(login)
	if s.Limiter != nil {
		for key, rule := range map[string]ratelimit.Rule{"login:account:" + login: loginPerAccount, "login:ip:" + reqctx.From(ctx).IP: loginPerAddress} {
			if ok, wait := s.Limiter.Allow(key, rule); !ok {
				s.Metrics.Inc("antrein_login_total", "outcome", "rate_limited")
				return Session{}, &fault.Error{Kind: fault.KindRateLimited, Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak percobaan masuk. Tunggu sebentar lalu coba lagi.", RetryAfter: wait}
			}
		}
	}
	account, err := s.Repo.AccountByLogin(ctx, login)
	if err != nil && !errors.Is(err, fault.ErrNotFound) {
		return Session{}, err
	}
	hash := account.PasswordHash
	if hash == "" {
		hash = dummyHash
	}
	if valid := secure.VerifyPassword(hash, password); !valid || account.ID == "" || !account.Active {
		s.Metrics.Inc("antrein_login_total", "outcome", "failed")
		if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionAuthLoginFailed, Actor: auditapp.Anonymous, EntityID: ids.New(), After: map[string]any{"outcome": "FAILED"}}); err != nil {
			return Session{}, err
		}
		return Session{}, auth.ErrInvalidCredentials
	}
	now := s.Now()
	family := auth.Family{ID: ids.New(), UserID: account.ID, CreatedAt: now, ExpiresAt: now.Add(s.Lifetimes.Absolute)}
	var session Session
	err = s.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.Repo.CreateFamily(ctx, family); err != nil {
			return err
		}
		if session, err = s.issue(ctx, family, now); err != nil {
			return err
		}
		if err := s.Repo.TouchLogin(ctx, account.ID, now); err != nil {
			return err
		}
		return s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionAuthLoginSucceeded, Actor: auditapp.User(account.ID), EntityID: family.ID,
			After: map[string]any{"outcome": "SUCCEEDED", "session_status": "ACTIVE"}})
	})
	if err != nil {
		return Session{}, err
	}
	s.Metrics.Inc("antrein_login_total", "outcome", "succeeded")
	return session, nil
}

func (s *Service) issue(ctx context.Context, family auth.Family, now time.Time) (Session, error) {
	remaining := family.ExpiresAt.Sub(now)
	session := Session{
		FamilyID: family.ID, Access: ids.Token(), Refresh: ids.Token(),
		AccessMaxAge: min(s.Lifetimes.Access, remaining), RefreshMaxAge: min(s.Lifetimes.RefreshIdle, remaining), FamilyMaxAge: remaining,
	}
	if err := s.Repo.AddCredential(ctx, ids.New(), family.ID, auth.KindAccess, s.Pepper.Sum(session.Access), now, now.Add(session.AccessMaxAge)); err != nil {
		return Session{}, err
	}
	if err := s.Repo.AddCredential(ctx, ids.New(), family.ID, auth.KindRefresh, s.Pepper.Sum(session.Refresh), now, now.Add(session.RefreshMaxAge)); err != nil {
		return Session{}, err
	}
	return session, nil
}

// Authenticate validates an access credential against PostgreSQL every time,
// so revocation is effective immediately.
func (s *Service) Authenticate(ctx context.Context, access string) (auth.Principal, error) {
	if access == "" {
		return auth.Principal{}, fault.ErrUnauthorized
	}
	principal, err := s.Repo.PrincipalByAccess(ctx, s.Pepper.Sum(access), s.Now())
	if errors.Is(err, fault.ErrNotFound) {
		return auth.Principal{}, fault.ErrUnauthorized
	}
	return principal, err
}

// Refresh rotates a single-use refresh credential. Presenting a consumed one
// revokes the whole family because theft and a race cannot be told apart.
func (s *Service) Refresh(ctx context.Context, refresh string) (Session, error) {
	if refresh == "" {
		return Session{}, fault.ErrUnauthorized
	}
	var session Session
	reused := false
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		reused = false
		now := s.Now()
		state, err := s.Repo.LockRefresh(ctx, s.Pepper.Sum(refresh))
		if errors.Is(err, fault.ErrNotFound) {
			return fault.ErrUnauthorized
		}
		if err != nil {
			return err
		}
		if state.Revoked || !state.UserActive || !now.Before(state.Family.ExpiresAt) {
			return fault.ErrUnauthorized
		}
		if state.Consumed {
			reused = true
			return s.revoke(ctx, state.Family.UserID, state.Family.ID, audit.ReasonSessionSecurityResponse, now)
		}
		if !now.Before(state.CredentialUntil) {
			return fault.ErrUnauthorized
		}
		if err := s.Repo.ConsumeRefresh(ctx, state.CredentialID, now); err != nil {
			return err
		}
		if err := s.Repo.ExpireAccess(ctx, state.Family.ID, now); err != nil {
			return err
		}
		session, err = s.issue(ctx, state.Family, now)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	if reused {
		s.Metrics.Inc("antrein_refresh_reuse_total")
		return Session{}, fault.ErrUnauthorized
	}
	return session, nil
}

func (s *Service) revoke(ctx context.Context, userID, familyID string, reason audit.ReasonCode, now time.Time) error {
	revoked, err := s.Repo.RevokeFamily(ctx, familyID, string(reason), now)
	if err != nil || !revoked {
		return err
	}
	return s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionAuthSessionRevoked, Actor: auditapp.User(userID), EntityID: familyID, Reason: string(reason),
		Before: map[string]any{"session_status": "ACTIVE"}, After: map[string]any{"session_status": "REVOKED", "revoked_at": now}})
}

// Logout revokes the family behind either credential. It is idempotent.
func (s *Service) Logout(ctx context.Context, access, refresh string) error {
	family, err := s.Family(ctx, access, refresh)
	if err != nil || family.ID == "" {
		return err
	}
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		return s.revoke(ctx, family.UserID, family.ID, audit.ReasonUserLogout, s.Now())
	})
}

// RevokeUser ends every session of a user, attributed to the acting user. It
// joins the caller's transaction so authority changes and revocation commit
// together.
func (s *Service) RevokeUser(ctx context.Context, actorID, userID string, reason audit.ReasonCode) error {
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		now := s.Now()
		families, err := s.Repo.RevokeUser(ctx, userID, string(reason), now)
		if err != nil {
			return err
		}
		for _, familyID := range families {
			if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionAuthSessionRevoked, Actor: auditapp.User(actorID), EntityID: familyID, Reason: string(reason),
				Before: map[string]any{"session_status": "ACTIVE"}, After: map[string]any{"session_status": "REVOKED", "revoked_at": now}}); err != nil {
				return err
			}
		}
		return nil
	})
}

// ChangePassword verifies the current password and revokes every session.
func (s *Service) ChangePassword(ctx context.Context, actor auth.Principal, current, next string) error {
	if s.Limiter != nil {
		if ok, wait := s.Limiter.Allow("password:"+actor.UserID, loginPerAccount); !ok {
			return &fault.Error{Kind: fault.KindRateLimited, Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi.", RetryAfter: wait}
		}
	}
	account, err := s.Repo.AccountByID(ctx, actor.UserID)
	if err != nil {
		return err
	}
	if !secure.VerifyPassword(account.PasswordHash, current) {
		return fault.InvalidField("currentPassword", "Kata sandi saat ini salah.")
	}
	if problem := auth.ValidatePassword(next, actor.Login); problem != "" {
		return fault.InvalidField("newPassword", problem)
	}
	hash := secure.HashPassword(next)
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.Repo.SetPassword(ctx, actor.UserID, hash, s.Now()); err != nil {
			return err
		}
		return s.RevokeUser(ctx, actor.UserID, actor.UserID, audit.ReasonCredentialChanged)
	})
}

// Family resolves the session family for CSRF binding and logout. An unknown
// credential yields an empty family rather than an error.
func (s *Service) Family(ctx context.Context, credentials ...string) (auth.Family, error) {
	for _, credential := range credentials {
		if credential == "" {
			continue
		}
		family, err := s.Repo.FamilyByDigest(ctx, s.Pepper.Sum(credential))
		if errors.Is(err, fault.ErrNotFound) {
			continue
		}
		if err != nil || s.Now().Before(family.ExpiresAt) {
			return family, err
		}
	}
	return auth.Family{}, nil
}

// PreAuthContext and FamilyContext name the server-known CSRF binding.
func PreAuthContext(value string) string { return "preauth:" + value }
func FamilyContext(id string) string     { return "family:" + id }

// IssueCSRF returns a signed double-submit value bound to one context.
func (s *Service) IssueCSRF(binding string) string {
	value := ids.Token() + "." + strconv.FormatInt(s.Now().Unix(), 10)
	return value + "." + s.signature(binding, value)
}

func (s *Service) signature(binding, value string) string {
	signed := s.CSRF.Sign(binding + "|" + value)
	return signed[strings.LastIndexByte(signed, '.')+1:]
}

// VerifyCSRF checks the header/cookie match, signature, binding, and age.
func (s *Service) VerifyCSRF(header, cookie, binding string, maxAge time.Duration) error {
	if header == "" || subtle.ConstantTimeCompare([]byte(header), []byte(cookie)) != 1 {
		return auth.ErrCSRF
	}
	index := strings.LastIndexByte(header, '.')
	if index <= 0 {
		return auth.ErrCSRF
	}
	value, signature := header[:index], header[index+1:]
	if subtle.ConstantTimeCompare([]byte(signature), []byte(s.signature(binding, value))) != 1 {
		return auth.ErrCSRF
	}
	_, issued, _ := strings.Cut(value, ".")
	seconds, err := strconv.ParseInt(issued, 10, 64)
	if err != nil || s.Now().Sub(time.Unix(seconds, 0)) > maxAge {
		return auth.ErrCSRF
	}
	return nil
}
