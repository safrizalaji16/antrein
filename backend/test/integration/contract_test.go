package integration

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/test/harness"
)

// TestEveryRouteIsDocumented keeps the router and api/openapi.yaml identical.
// Response shapes are checked by the harness on every request in this suite.
func TestEveryRouteIsDocumented(t *testing.T) {
	t.Parallel()
	contract, err := harness.LoadContract()
	if err != nil {
		t.Fatal(err)
	}
	served, documented := harness.New(t).Router.Routes(), contract.Operations()
	slices.Sort(served)
	for _, route := range served {
		if !slices.Contains(documented, route) {
			t.Errorf("%s is served but not documented", route)
		}
	}
	for _, route := range documented {
		if !slices.Contains(served, route) {
			t.Errorf("%s is documented but not served", route)
		}
	}
}

// TestReadModelsMatchTheContract touches read models the journeys skip.
func TestReadModelsMatchTheContract(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service, location := env.Service("JKT", "CS"), env.Location("JKT")
	officer, supervisor, admin := env.Login("petugas1.jkt"), env.Login("supervisor.jkt"), env.Login("admin")
	officer.OpenCounter(1)
	for person := range 3 {
		officer.WalkIn(service, person)
	}
	ticket := officer.Next()
	env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 9)).OK(t)
	officer.Get("/api/v1/staff/workspace").OK(t)
	officer.Get("/api/v1/staff/locations").OK(t)
	officer.Get("/api/v1/staff/counters?locationId=" + location).OK(t)
	officer.Get("/api/v1/staff/queues/" + ticket.ID).OK(t)
	for _, query := range []string{"", "&status=CHECKED_IN,CALLED", "&q=CS-001", "&q=081200000009", "&q=contoh", "&pageSize=2", "&date=" + env.Today() + "&serviceId=" + service} {
		officer.Get("/api/v1/staff/queues?locationId=" + location + query).OK(t)
	}
	supervisor.Get("/api/v1/staff/operations?locationId=" + location).OK(t)
	supervisor.Get("/api/v1/admin/holidays?locationId=" + location).OK(t)
	supervisor.Get("/api/v1/audit-logs?action=queue.called").OK(t)
	for _, path := range []string{"users", "roles", "locations", "services?locationId=" + location, "counters", "services/" + service + "/schedule"} {
		admin.Get("/api/v1/admin/" + path).OK(t)
	}
	env.Anonymous().Get("/api/v1/displays/JKT").OK(t)
	env.Anonymous().Get("/api/v1/services/" + service + "/availability").OK(t)
	admin.Post("/api/v1/auth/logout-all", nil).OK(t)
	target := harness.Value[string](env, `SELECT id::text FROM users WHERE login = 'petugas2.jkt'`)
	env.Login("admin").Post("/api/v1/admin/users/"+target+"/reset-password", map[string]string{"password": "sandi-pengganti-aman"}).OK(t)
}

// Every route is internal unless it is listed here. A new route therefore
// fails this test until its access is a decision.
var publicRoutes = map[string]bool{
	"GET /healthz":                                          true,
	"GET /readyz":                                           true,
	"GET /api/v1/auth/csrf":                                 true,
	"POST /api/v1/auth/login":                               true,
	"POST /api/v1/auth/logout":                              true, // ending no session is harmless and must not fail
	"GET /api/v1/locations":                                 true,
	"GET /api/v1/locations/{code}/services":                 true,
	"GET /api/v1/services/{id}/availability":                true,
	"GET /api/v1/displays/{code}":                           true,
	"GET /api/v1/displays/{code}/events":                    true,
	"POST /api/v1/queues":                                   true,
	"GET /api/v1/queues/{publicId}":                         true,
	"GET /api/v1/queues/{publicId}/events":                  true,
	"POST /api/v1/queues/{publicId}/check-in":               true,
	"POST /api/v1/queues/{publicId}/cancel":                 true,
	"PUT /api/v1/queues/{publicId}/notification-preference": true,
	"POST /api/v1/queues/{publicId}/notifications/{id}/ack": true,
}

func TestEveryInternalRouteRefusesStrangers(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	stranger, officer := env.Anonymous(), env.Login("petugas1.jkt")
	stranger.Get("/api/v1/auth/csrf").OK(t)
	placeholder := regexp.MustCompile(`\{[^}]+\}`)
	send := func(client *harness.Client, route string) harness.Response {
		method, path, _ := strings.Cut(route, " ")
		path = placeholder.ReplaceAllString(path, ids.New())
		switch method {
		case http.MethodGet:
			return client.Get(path)
		case http.MethodDelete:
			return client.Delete(path)
		case http.MethodPut:
			return client.Put(path, map[string]any{})
		default:
			return client.Post(path, map[string]any{})
		}
	}
	internal := 0
	for _, route := range env.Router.Routes() {
		if publicRoutes[route] {
			continue
		}
		internal++
		if response := send(stranger, route); response.Status != http.StatusUnauthorized {
			t.Errorf("anonymous %s = %d %s", route, response.Status, response.Body)
		}
		// An officer has no administrative capability, whatever the request contains.
		if strings.Contains(route, " /api/v1/admin/") || strings.Contains(route, "/audit-logs") {
			if response := send(officer, route); response.Status != http.StatusForbidden {
				t.Errorf("officer %s = %d %s", route, response.Status, response.Body)
			}
		}
	}
	if internal < 40 {
		t.Errorf("only %d internal routes were checked", internal)
	}
	if changes := harness.Value[int](env, `SELECT count(*)::int FROM audit_logs WHERE action NOT LIKE 'auth.%' AND occurred_at >= $1`, harness.Start); changes != 0 {
		t.Errorf("%d changes were recorded for refused requests", changes)
	}
}
