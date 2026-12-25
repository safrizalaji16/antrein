package integration

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/safrizalaji16/antrein/backend/test/harness"
)

const (
	accessCookie  = "__Host-antrein-access"
	refreshCookie = "__Secure-antrein-refresh"
)

func TestSessionLifecycle(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	client := env.Anonymous()
	client.Post("/api/v1/auth/login", map[string]string{"login": "petugas1.jkt", "password": harness.Password}).Fails(t, 403, "CSRF_REJECTED")
	client.Get("/api/v1/auth/csrf").OK(t)
	client.Post("/api/v1/auth/login", map[string]string{"login": "petugas1.jkt", "password": "salah-sekali-ya"}).Fails(t, 401, "INVALID_CREDENTIALS")
	client.Post("/api/v1/auth/login", map[string]string{"login": "tidak-ada", "password": harness.Password}).Fails(t, 401, "INVALID_CREDENTIALS")
	client.Post("/api/v1/auth/login", map[string]string{"login": " PETUGAS1.JKT ", "password": harness.Password}).OK(t)
	client.Get("/api/v1/auth/session").OK(t)

	// Access credentials last 15 minutes; refresh rotates both.
	oldAccess, oldRefresh := client.Cookie(accessCookie), client.Cookie(refreshCookie)
	client.Refresh().OK(t)
	if client.Cookie(accessCookie) == oldAccess || client.Cookie(refreshCookie) == oldRefresh {
		t.Fatal("refresh must rotate both credentials")
	}
	stale := env.Anonymous()
	stale.SetCookie(accessCookie, oldAccess)
	stale.Get("/api/v1/auth/session").Fails(t, 401, "UNAUTHORIZED")

	// Replaying a consumed refresh credential revokes the whole family.
	thief := env.Anonymous()
	thief.SetCookie(refreshCookie, oldRefresh)
	thief.Get("/api/v1/auth/csrf").OK(t)
	thief.Refresh().Fails(t, 401, "UNAUTHORIZED")
	client.Get("/api/v1/auth/session").Fails(t, 401, "UNAUTHORIZED")
	if reason := harness.Value[string](env, `SELECT revoke_reason FROM auth_session_families WHERE revoked_at IS NOT NULL`); reason != "SESSION_SECURITY_RESPONSE" {
		t.Errorf("reason = %s", reason)
	}

	// The absolute lifetime ends a session even with continuous refreshes.
	client = env.Login("petugas1.jkt")
	for range 48 {
		env.Clock.Advance(14*time.Minute + 59*time.Second)
		client.Refresh().OK(t)
	}
	env.Clock.Advance(time.Minute)
	client.Refresh().Fails(t, 401, "UNAUTHORIZED")

	client = env.Login("petugas1.jkt")
	other := env.Login("petugas1.jkt")
	client.Post("/api/v1/auth/logout", nil).OK(t)
	client.Get("/api/v1/auth/session").Fails(t, 401, "UNAUTHORIZED")
	other.Get("/api/v1/auth/session").OK(t)
	other.Post("/api/v1/auth/password", map[string]string{"currentPassword": harness.Password, "newPassword": "kata-sandi-baru-aman"}).OK(t)
	other.Get("/api/v1/auth/session").Fails(t, 401, "UNAUTHORIZED")

	if stored := harness.Value[string](env, `SELECT string_agg(encode(digest, 'escape'), ' ') FROM auth_credentials`); strings.Contains(stored, oldAccess) {
		t.Error("credentials must be stored as digests")
	}
}

func TestBrowserControls(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	client := env.Login("petugas1.jkt")
	attempt := func(change func(*http.Request)) harness.Response {
		request := client.Request(http.MethodPost, "/api/v1/staff/queues/next", struct{}{})
		change(request)
		return client.Send(request)
	}
	attempt(func(r *http.Request) { r.Header.Del("X-CSRF-Token") }).Fails(t, 403, "CSRF_REJECTED")
	attempt(func(r *http.Request) { r.Header.Set("X-CSRF-Token", "palsu") }).Fails(t, 403, "CSRF_REJECTED")
	attempt(func(r *http.Request) { r.Header.Del("Origin") }).Fails(t, 403, "CSRF_REJECTED")
	attempt(func(r *http.Request) { r.Header.Set("Origin", "https://jahat.example") }).Fails(t, 403, "CROSS_ORIGIN_REJECTED")
	attempt(func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }).Fails(t, 403, "CROSS_ORIGIN_REJECTED")

	// A token from another session does not validate.
	foreign := env.Login("petugas2.jkt").Cookie("__Host-antrein-csrf")
	client.SetCookie("__Host-antrein-csrf", foreign)
	client.Post("/api/v1/staff/queues/next", nil).Fails(t, 403, "CSRF_REJECTED")

	response := env.Anonymous().Get("/api/v1/locations")
	if response.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Error("the API is same-origin only")
	}
}

func TestRolesAndLocationScope(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	jakarta, denpasar := env.Location("JKT"), env.Location("DPS")
	service := env.Service("JKT", "CS")
	issued := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 1)))
	id := ticketID(env, issued)

	for _, path := range []string{"/api/v1/staff/workspace", "/api/v1/admin/users", "/api/v1/audit-logs", "/api/v1/reports/queues?from=2026-12-01&to=2026-12-07", "/api/v1/staff/realtime?locationId=" + jakarta} {
		env.Anonymous().Get(path).Fails(t, 401, "UNAUTHORIZED")
	}
	outsider := env.Login("petugas1.dps")
	outsider.Get("/api/v1/staff/queues/"+id).Fails(t, 404, "RESOURCE_NOT_FOUND")
	outsider.Act(id, "cancel", map[string]string{"reason": "DUPLICATE_TICKET"}).Fails(t, 404, "RESOURCE_NOT_FOUND")
	outsider.Get("/api/v1/staff/queues?locationId="+jakarta).Fails(t, 403, "FORBIDDEN")
	outsider.Post("/api/v1/staff/queues", harness.Booking(service, env.Today(), 2)).Fails(t, 403, "FORBIDDEN")
	outsider.Post("/api/v1/staff/counter-sessions", map[string]string{"counterId": env.Counter("JKT", 1)}).Fails(t, 404, "RESOURCE_NOT_FOUND")

	officer := env.Login("petugas1.jkt")
	officer.Get("/api/v1/admin/locations").Fails(t, 403, "FORBIDDEN")
	officer.Get("/api/v1/staff/operations?locationId="+jakarta).Fails(t, 403, "FORBIDDEN")
	officer.Get("/api/v1/audit-logs").Fails(t, 403, "FORBIDDEN")
	supervisor := env.Login("supervisor.jkt")
	supervisor.Get("/api/v1/staff/operations?locationId=" + jakarta).OK(t)
	supervisor.Get("/api/v1/staff/operations?locationId="+denpasar).Fails(t, 403, "FORBIDDEN")
	supervisor.Get("/api/v1/admin/services").Fails(t, 403, "FORBIDDEN")

	scoped := env.Login("admin.jkt")
	if body := string(scoped.Get("/api/v1/admin/services").OK(t).Body); strings.Contains(body, env.Service("DPS", "CS")) {
		t.Error("a scoped administrator must not see other locations")
	}
	scoped.Post("/api/v1/admin/locations", map[string]any{"code": "BDG", "name": "Bandung", "timezone": "Asia/Jakarta", "displayRecentLimit": 6}).Fails(t, 403, "FORBIDDEN")
	account := map[string]any{"name": "Petugas Baru", "login": "petugas9.jkt", "role": "OFFICER", "status": "ACTIVE", "locationIds": []string{jakarta}, "password": harness.Password}
	scoped.Post("/api/v1/admin/users", account).OK(t)
	account["login"], account["locationIds"] = "petugas9.dps", []string{denpasar}
	scoped.Post("/api/v1/admin/users", account).Fails(t, 403, "FORBIDDEN")
	account["login"], account["role"], account["locationIds"] = "naik.pangkat", "ADMIN", []string{}
	scoped.Post("/api/v1/admin/users", account).Fails(t, 403, "FORBIDDEN")
}

func TestAccountChangesRevokeSessions(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	admin, officer := env.Login("admin"), env.Login("petugas1.jkt")
	jakarta := env.Location("JKT")
	id := harness.Value[string](env, `SELECT id::text FROM users WHERE login = 'petugas1.jkt'`)
	change := map[string]any{"name": "Petugas Satu", "login": "petugas1.jkt", "role": "SUPERVISOR", "status": "ACTIVE", "locationIds": []string{jakarta}}
	session := officer.OpenCounter(1)
	admin.Put("/api/v1/admin/users/"+id, change).Fails(t, 409, "USER_HAS_ACTIVE_SESSION")
	officer.Post("/api/v1/staff/counter-sessions/"+session+"/close", nil).OK(t)
	admin.Put("/api/v1/admin/users/"+id, change).OK(t)
	officer.Get("/api/v1/auth/session").Fails(t, 401, "UNAUTHORIZED")

	change["role"], change["status"] = "OFFICER", "INACTIVE"
	admin.Put("/api/v1/admin/users/"+id, change).OK(t)
	blocked := env.Anonymous()
	blocked.Get("/api/v1/auth/csrf")
	blocked.Post("/api/v1/auth/login", map[string]string{"login": "petugas1.jkt", "password": harness.Password}).Fails(t, 401, "INVALID_CREDENTIALS")

	self := harness.Value[string](env, `SELECT id::text FROM users WHERE login = 'admin'`)
	response := admin.Put("/api/v1/admin/users/"+self, map[string]any{"name": "Administrator", "login": "admin", "role": "OFFICER", "status": "ACTIVE", "locationIds": []string{jakarta}})
	if response.Status != http.StatusConflict {
		t.Errorf("an administrator must not change their own access: %d %s", response.Status, response.Body)
	}
}

func TestDatabaseRolesAreLeastPrivilege(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	for name, statement := range map[string]string{
		"API rewrites audit":     `UPDATE audit_logs SET action = 'x'`,
		"API deletes audit":      `DELETE FROM audit_logs`,
		"API rewrites history":   `UPDATE queue_events SET new_status = 'COMPLETED'`,
		"API deletes tickets":    `DELETE FROM queue_tickets`,
		"API changes privileges": `UPDATE role_permissions SET permission = 'users.manage'`,
		"API runs DDL":           `CREATE TABLE mine (id int)`,
	} {
		if _, err := env.API.DB.Pool.Exec(t.Context(), statement); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, statement := range map[string]string{
		"worker rewrites audit": `UPDATE audit_logs SET action = 'x'`,
		"worker reads nothing it can forge": `INSERT INTO auth_credentials (id, family_id, kind, digest, issued_at, expires_at)
			VALUES (uuidv7(), uuidv7(), 'ACCESS', '\x00', now(), now())`,
	} {
		if _, err := env.Worker.DB.Pool.Exec(t.Context(), statement); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
