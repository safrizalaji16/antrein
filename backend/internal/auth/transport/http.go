// Package transport maps ADR-0003 cookies, CSRF, and origin checks to HTTP.
package transport

import (
	"net/http"
	"time"

	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	authapp "github.com/safrizalaji16/antrein/backend/internal/auth/app"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
)

const (
	accessCookie  = "__Host-antrein-access"
	refreshCookie = "__Secure-antrein-refresh"
	csrfCookie    = "__Host-antrein-csrf"
	preAuthCookie = "__Host-antrein-preauth"
	refreshPath   = "/api/v1/auth"
)

// Handler owns the authentication endpoints and the internal guard.
type Handler struct {
	Service *authapp.Service
	Origin  string
	MaxAge  time.Duration // absolute session lifetime
}

func (h Handler) Register(router *httpserver.Router) {
	router.Handle("GET /api/v1/auth/csrf", h.csrf)
	router.Handle("POST /api/v1/auth/login", h.login)
	router.Handle("GET /api/v1/auth/session", h.session, h.Internal)
	router.Handle("POST /api/v1/auth/refresh", h.refresh)
	router.Handle("POST /api/v1/auth/logout", h.logout)
	router.Handle("POST /api/v1/auth/logout-all", h.logoutAll, h.Internal)
	router.Handle("POST /api/v1/auth/password", h.password, h.Internal)
}

func value(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func set(w http.ResponseWriter, name, content, path string, httpOnly bool, sameSite http.SameSite, maxAge time.Duration) {
	seconds := int(maxAge.Seconds())
	if seconds <= 0 {
		seconds = -1 // emits Max-Age=0
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: content, Path: path, Secure: true, HttpOnly: httpOnly, SameSite: sameSite, MaxAge: seconds})
}

func clearAll(w http.ResponseWriter) {
	set(w, accessCookie, "", "/", true, http.SameSiteLaxMode, 0)
	set(w, refreshCookie, "", refreshPath, true, http.SameSiteLaxMode, 0)
	set(w, csrfCookie, "", "/", false, http.SameSiteStrictMode, 0)
	set(w, preAuthCookie, "", "/", true, http.SameSiteStrictMode, 0)
}

// browserMutation enforces the exact-origin and Fetch Metadata requirements.
func (h Handler) browserMutation(r *http.Request) error {
	if r.Header.Get("Origin") != h.Origin || r.Header.Get("Sec-Fetch-Site") != "same-origin" {
		return auth.ErrCSRF
	}
	return nil
}

func (h Handler) verify(r *http.Request, binding string, maxAge time.Duration) error {
	if err := h.browserMutation(r); err != nil {
		return err
	}
	return h.Service.VerifyCSRF(r.Header.Get("X-CSRF-Token"), value(r, csrfCookie), binding, maxAge)
}

// Internal authenticates every protected route and applies CSRF controls to
// every state-changing method. Capability and scope are checked by use cases.
func (h Handler) Internal(next httpserver.Handler) httpserver.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		principal, err := h.Service.Authenticate(r.Context(), value(r, accessCookie))
		if err != nil {
			return err
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if err := h.verify(r, authapp.FamilyContext(principal.FamilyID), h.MaxAge); err != nil {
				return err
			}
		}
		return next(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
	}
}

// Holding is Internal for one capability. The location of the request is
// checked later by the use case, which knows the resource.
func (h Handler) Holding(permission auth.Permission) httpserver.Middleware {
	return func(next httpserver.Handler) httpserver.Handler {
		return h.Internal(func(w http.ResponseWriter, r *http.Request) error {
			if err := auth.PrincipalFrom(r.Context()).Require(permission, ""); err != nil {
				return err
			}
			return next(w, r)
		})
	}
}

func (h Handler) csrf(w http.ResponseWriter, r *http.Request) error {
	family, err := h.Service.Family(r.Context(), value(r, accessCookie), value(r, refreshCookie))
	if err != nil {
		return err
	}
	binding, maxAge := authapp.FamilyContext(family.ID), h.MaxAge
	if family.ID == "" {
		preAuth := ids.Token()
		binding, maxAge = authapp.PreAuthContext(preAuth), authapp.PreAuthTTL
		set(w, preAuthCookie, preAuth, "/", true, http.SameSiteStrictMode, authapp.PreAuthTTL)
	}
	token := h.Service.IssueCSRF(binding)
	set(w, csrfCookie, token, "/", false, http.SameSiteStrictMode, maxAge)
	return httpserver.Data(w, http.StatusOK, map[string]string{"csrfToken": token})
}

func (h Handler) install(w http.ResponseWriter, session authapp.Session) {
	set(w, accessCookie, session.Access, "/", true, http.SameSiteLaxMode, session.AccessMaxAge)
	set(w, refreshCookie, session.Refresh, refreshPath, true, http.SameSiteLaxMode, session.RefreshMaxAge)
	set(w, csrfCookie, h.Service.IssueCSRF(authapp.FamilyContext(session.FamilyID)), "/", false, http.SameSiteStrictMode, session.FamilyMaxAge)
	set(w, preAuthCookie, "", "/", true, http.SameSiteStrictMode, 0)
}

type sessionView struct {
	User struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Login    string `json:"login"`
		Role     string `json:"role"`
		RoleName string `json:"roleName"`
	} `json:"user"`
	Permissions []string  `json:"permissions"`
	GlobalScope bool      `json:"globalScope"`
	LocationIDs []string  `json:"locationIds"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

func view(principal auth.Principal) sessionView {
	output := sessionView{Permissions: principal.Permissions, GlobalScope: principal.Global, LocationIDs: principal.LocationIDs, ExpiresAt: principal.ExpiresAt}
	output.User.ID, output.User.Name, output.User.Login = principal.UserID, principal.Name, principal.Login
	output.User.Role, output.User.RoleName = principal.Role, principal.RoleName
	return output
}

func (h Handler) login(w http.ResponseWriter, r *http.Request) error {
	if err := h.verify(r, authapp.PreAuthContext(value(r, preAuthCookie)), authapp.PreAuthTTL); err != nil {
		return err
	}
	var input struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := httpserver.Decode(w, r, &input); err != nil {
		return err
	}
	problems := fault.Fields{}
	if input.Login == "" || len(input.Login) > 120 {
		problems.Add("login", "Isi nama pengguna.")
	}
	if input.Password == "" || len(input.Password) > 512 {
		problems.Add("password", "Isi kata sandi.")
	}
	if err := problems.Err(); err != nil {
		return err
	}
	session, err := h.Service.Login(r.Context(), input.Login, input.Password)
	if err != nil {
		return err
	}
	principal, err := h.Service.Authenticate(r.Context(), session.Access)
	if err != nil {
		return err
	}
	h.install(w, session)
	return httpserver.Data(w, http.StatusOK, view(principal))
}

func (h Handler) session(w http.ResponseWriter, r *http.Request) error {
	return httpserver.Data(w, http.StatusOK, view(auth.PrincipalFrom(r.Context())))
}

func (h Handler) refresh(w http.ResponseWriter, r *http.Request) error {
	refresh := value(r, refreshCookie)
	family, err := h.Service.Family(r.Context(), refresh)
	if err != nil {
		return err
	}
	if family.ID == "" {
		clearAll(w)
		return fault.ErrUnauthorized
	}
	if err := h.verify(r, authapp.FamilyContext(family.ID), h.MaxAge); err != nil {
		return err
	}
	session, err := h.Service.Refresh(r.Context(), refresh)
	if err != nil {
		clearAll(w)
		return err
	}
	h.install(w, session)
	return httpserver.NoContent(w)
}

func (h Handler) logout(w http.ResponseWriter, r *http.Request) error {
	access, refresh := value(r, accessCookie), value(r, refreshCookie)
	family, err := h.Service.Family(r.Context(), access, refresh)
	if err != nil {
		return err
	}
	if family.ID == "" {
		// Nothing to revoke: only origin controls apply to clearing cookies.
		if err := h.browserMutation(r); err != nil {
			return err
		}
	} else {
		if err := h.verify(r, authapp.FamilyContext(family.ID), h.MaxAge); err != nil {
			return err
		}
		if err := h.Service.Logout(r.Context(), access, refresh); err != nil {
			return err
		}
	}
	clearAll(w)
	return httpserver.NoContent(w)
}

func (h Handler) logoutAll(w http.ResponseWriter, r *http.Request) error {
	principal := auth.PrincipalFrom(r.Context())
	if err := h.Service.RevokeUser(r.Context(), principal.UserID, principal.UserID, audit.ReasonUserLogout); err != nil {
		return err
	}
	clearAll(w)
	return httpserver.NoContent(w)
}

func (h Handler) password(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := httpserver.Decode(w, r, &input); err != nil {
		return err
	}
	if len(input.CurrentPassword) > 512 || len(input.NewPassword) > 512 {
		return fault.InvalidField("newPassword", "Kata sandi maksimal 128 karakter.")
	}
	if err := h.Service.ChangePassword(r.Context(), auth.PrincipalFrom(r.Context()), input.CurrentPassword, input.NewPassword); err != nil {
		return err
	}
	clearAll(w)
	return httpserver.NoContent(w)
}
