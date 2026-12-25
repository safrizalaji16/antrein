package integration

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/safrizalaji16/antrein/backend/internal/platform/bootstrap"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/test/harness"
)

func TestRetentionErasesExpiredData(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service, officer := env.Service("JKT", "CS"), env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	for person := range 11 {
		issued := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), person)))
		env.Anonymous().Post("/api/v1/queues/"+issued.PublicID+"/cancel", map[string]bool{"confirm": true}).OK(t)
	}
	walkIn := officer.WalkIn(service, 50)
	ticket := officer.Next()
	officer.Act(ticket.ID, "serve", nil).OK(t)
	officer.Act(ticket.ID, "complete", nil).OK(t)
	waiting := officer.WalkIn(service, 51) // never served: must not be deleted
	env.Dispatch()
	held := harness.Value[string](env, `SELECT id::text FROM queue_tickets WHERE status = 'CANCELLED' ORDER BY queue_sequence LIMIT 1`)

	env.Clock.Advance(7*24*time.Hour + time.Minute)
	env.Anonymous().Get("/api/v1/queues/"+walkIn.PublicID).Fails(t, 404, "TICKET_NOT_FOUND")
	run := func() {
		t.Helper()
		if err := env.Worker.Retention.Run(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	run()
	if count := harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets`); count != 13 {
		t.Fatalf("tickets were deleted early: %d", count)
	}
	if count := harness.Value[int](env, `SELECT (SELECT count(*) FROM idempotency_keys)::int + (SELECT count(*) FROM outbox_events)::int + (SELECT count(*) FROM realtime_events)::int`); count != 0 {
		t.Errorf("short-lived records remain: %d", count)
	}

	env.Exec(`INSERT INTO legal_holds (id, ticket_id, case_id, legal_basis, created_at, review_at) VALUES (uuidv7(), $1, 'KASUS-1', 'Permintaan resmi', $2, $3)`,
		held, env.Clock.Now(), env.Clock.Now().Add(89*24*time.Hour))
	env.Clock.Set(harness.Start.AddDate(0, 0, 90).Add(time.Hour))
	run()
	run()
	remaining := harness.Value[[]string](env, `SELECT array_agg(status ORDER BY status) FROM queue_tickets`)
	if strings.Join(remaining, " ") != "CANCELLED CHECKED_IN" {
		t.Fatalf("remaining = %v", remaining)
	}
	if env.Status(waiting.Ticket.ID) != "CHECKED_IN" || env.Status(held) != "CANCELLED" {
		t.Error("nonterminal and held tickets must stay")
	}
	if count := harness.Value[int](env, `SELECT count(*)::int FROM deletion_ledger`); count != 11 {
		t.Errorf("ledger = %d", count)
	}
	created, completed := harness.Value[*int](env, `SELECT created_count FROM ticket_daily_aggregates`), harness.Value[*int](env, `SELECT completed_count FROM ticket_daily_aggregates`)
	if created == nil || *created != 13 || completed != nil {
		t.Errorf("aggregates must be complete and suppress small cells: %v %v", created, completed)
	}
	if exposed := harness.Value[int](env, `SELECT count(*)::int FROM audit_logs WHERE ip_address IS NOT NULL OR user_agent IS NOT NULL`); exposed != 0 {
		t.Errorf("audit rows still hold addresses: %d", exposed)
	}
	env.Clock.Advance(90 * 24 * time.Hour)
	run()
	if count := harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets`); count != 1 {
		t.Errorf("a lapsed hold must release its ticket: %d", count)
	}
}

func TestDeactivatedAccountsAreAnonymized(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	admin := env.Login("admin")
	id := harness.Value[string](env, `SELECT id::text FROM users WHERE login = 'petugas2.jkt'`)
	admin.Put("/api/v1/admin/users/"+id, map[string]any{"name": "Petugas Dua", "login": "petugas2.jkt", "role": "OFFICER", "status": "INACTIVE", "locationIds": []string{env.Location("JKT")}}).OK(t)
	env.Clock.Advance(91 * 24 * time.Hour)
	if err := env.Worker.Retention.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if name := harness.Value[string](env, `SELECT name || login FROM users WHERE id = $1`, id); strings.Contains(name, "Petugas") || strings.Contains(name, "petugas2") {
		t.Errorf("account = %s", name)
	}
	if body := string(env.Login("admin").Get("/api/v1/admin/users").OK(t).Body); strings.Contains(body, id) {
		t.Error("an erased account must not be manageable")
	}
}

// stream reads server-sent events from a real HTTP connection.
type stream struct {
	events chan [2]string
	close  func()
}

func open(t *testing.T, address string, header http.Header) *stream {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header = header
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || !strings.HasPrefix(response.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("stream = %d %s", response.StatusCode, response.Header.Get("Content-Type"))
	}
	output := &stream{events: make(chan [2]string, 100), close: cancel}
	go func() {
		defer func() { _ = response.Body.Close(); close(output.events) }()
		var name, id string
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			switch line := scanner.Text(); {
			case strings.HasPrefix(line, "event: "):
				name = line[7:]
			case strings.HasPrefix(line, "id: "):
				id = line[4:]
			case line == "" && name != "":
				output.events <- [2]string{name, id}
				name, id = "", ""
			}
		}
	}()
	t.Cleanup(cancel)
	return output
}

// expect waits for one event. Other hints may arrive first because the hub also
// delivers changes committed just before the stream opened.
func (s *stream) expect(t *testing.T, name string) string {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case event, open := <-s.events:
			if !open {
				t.Fatalf("the stream closed before %s", name)
			}
			if event[0] == name {
				return event[1]
			}
		case <-timeout:
			t.Fatalf("no %s within five seconds", name)
		}
	}
}

func TestStreamsDeliverReplayAndDrain(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	server := httptest.NewServer(env.Router)
	t.Cleanup(server.Close) // runs after the streams below are closed
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go env.Hub.Run(ctx)

	service, officer := env.Service("JKT", "CS"), env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	issued := officer.WalkIn(service, 1)
	env.Dispatch()
	address := server.URL + "/api/v1/queues/" + issued.PublicID + "/events"
	ticket, display := open(t, address, http.Header{}), open(t, server.URL+"/api/v1/displays/JKT/events", http.Header{})
	ticket.expect(t, "stream.ready")
	display.expect(t, "stream.ready")

	officer.Next()
	env.Dispatch()
	cursor := ticket.expect(t, "queue.updated")
	display.expect(t, "display.updated")
	if !ids.Valid(cursor) {
		t.Fatalf("cursor = %q", cursor)
	}
	ticket.close()

	// Hints missed while disconnected are replayed from the cursor.
	env.Clock.Advance(time.Minute)
	officer.Act(issued.Ticket.ID, "recall", nil).OK(t)
	env.Dispatch()
	resumed := open(t, address+"?lastEventId="+cursor, http.Header{})
	resumed.expect(t, "stream.ready")
	resumed.expect(t, "queue.updated")

	// An unknown cursor falls back to REST reconciliation.
	lost := open(t, address, http.Header{"Last-Event-Id": {ids.New()}})
	lost.expect(t, "stream.ready")
	lost.expect(t, "reconcile.required")

	env.Hub.Drain()
	resumed.expect(t, "server.draining")
	response, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusServiceUnavailable || response.Header.Get("Retry-After") == "" {
		t.Errorf("a draining process must refuse streams: %d", response.StatusCode)
	}
}

// ADR-0004: clients poll while the outbox worker is late, so an open stream
// must never stay silent about a committed change.
func TestStreamsStepAsideWhileTheWorkerIsLate(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	server := httptest.NewServer(env.Router)
	t.Cleanup(server.Close) // runs after the streams below are closed
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go env.Hub.Run(ctx)

	service, officer := env.Service("JKT", "CS"), env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	issued := officer.WalkIn(service, 1)
	env.Dispatch()
	address := server.URL + "/api/v1/queues/" + issued.PublicID + "/events"
	live := open(t, address, http.Header{})
	live.expect(t, "stream.ready")

	officer.Next() // committed, but no worker dispatches it
	env.Clock.Advance(3 * time.Second)
	live.expect(t, "reconcile.required")
	if _, open := <-live.events; open {
		t.Error("the stream must end")
	}
	env.Anonymous().Get("/api/v1/queues/"+issued.PublicID+"/events").Fails(t, http.StatusServiceUnavailable, "REALTIME_UNAVAILABLE")

	env.Dispatch()
	deadline := time.Now().Add(5 * time.Second)
	for env.Hub.Suspended() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	open(t, address, http.Header{}).expect(t, "stream.ready")
}

func TestStreamLimits(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	server := httptest.NewServer(env.Router)
	t.Cleanup(server.Close) // runs after the streams below are closed
	issued := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(env.Service("JKT", "CS"), env.Today(), 1)))
	address := server.URL + "/api/v1/queues/" + issued.PublicID + "/events"
	for range 4 {
		open(t, address, http.Header{}).expect(t, "stream.ready")
	}
	response, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusTooManyRequests {
		t.Errorf("fifth stream = %d", response.StatusCode)
	}
}

func TestPollingUsesValidators(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	issued := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 1)))
	client := env.Anonymous()
	path := "/api/v1/queues/" + issued.PublicID
	first := client.Get(path).OK(t)
	if policy := first.Header.Get("Cache-Control"); policy != "no-store" {
		t.Errorf("a ticket may be cached: %q", policy)
	}
	tag := first.Header.Get("ETag")
	request := client.Request(http.MethodGet, path, nil)
	request.Header.Set("If-None-Match", tag)
	if response := client.Send(request); response.Status != http.StatusNotModified || len(response.Body) != 0 {
		t.Errorf("unchanged ticket = %d", response.Status)
	}
	client.Post(path+"/cancel", map[string]bool{"confirm": true}).OK(t)
	if response := client.Send(request.Clone(context.Background())); response.Status != http.StatusOK {
		t.Errorf("changed ticket = %d", response.Status)
	}
}

func TestReadinessAndErrorEnvelope(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	client := env.Anonymous()
	client.Get("/healthz").OK(t)
	client.Get("/readyz").OK(t)
	env.Exec(`UPDATE schema_migrations SET version = 1`)
	client.Get("/readyz").Fails(t, 503, "NOT_READY")
	response := client.Get("/api/v1/queues/tidak-ada")
	response.Fails(t, 404, "TICKET_NOT_FOUND")
	var body struct {
		Error struct {
			Message   string `json:"message"`
			RequestID string `json:"requestId"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body, &body); err != nil || body.Error.Message == "" || body.Error.RequestID != response.Header.Get("X-Request-ID") {
		t.Errorf("envelope = %s", response.Body)
	}
}

func TestPoisonEventBecomesDeadLetterWithoutBlocking(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	poison := ids.New()
	env.Exec(`INSERT INTO outbox_events (id, event_type, event_version, location_id, payload, occurred_at, next_attempt_at)
		SELECT $1, 'service.updated', 1, id, '{"serviceIds": "bukan-daftar"}', $2, $2 FROM locations WHERE code = 'JKT'`, poison, env.Clock.Now())
	env.Anonymous().Post("/api/v1/queues", harness.Booking(env.Service("JKT", "CS"), env.Today(), 1)).OK(t)
	env.Dispatch()
	if pending := harness.Value[int](env, `SELECT count(*)::int FROM outbox_events WHERE published_at IS NULL`); pending != 1 {
		t.Fatalf("a broken event must not block others: %d pending", pending)
	}
	for range 8 {
		env.Clock.Advance(6 * time.Minute)
		env.Dispatch()
	}
	owner := &db.DB{Pool: env.OwnerPool()}
	letters, err := bootstrap.DeadLetters(t.Context(), owner)
	if err != nil || len(letters) != 1 || letters[0].ID != poison || letters[0].Attempts != 8 {
		t.Fatalf("dead letters = %+v, err = %v", letters, err)
	}
	ctx := bootstrap.WithRequest(t.Context())
	if err := bootstrap.Redrive(ctx, owner, env.Clock.Now, poison, "petugas1.jkt"); err == nil {
		t.Error("only an administrator may redrive")
	}
	env.Exec(`UPDATE outbox_events SET payload = '{}' WHERE id = $1`, poison)
	if err := bootstrap.Redrive(ctx, owner, env.Clock.Now, poison, "admin"); err != nil {
		t.Fatal(err)
	}
	env.Dispatch()
	if published := harness.Value[bool](env, `SELECT published_at IS NOT NULL FROM outbox_events WHERE id = $1`, poison); !published {
		t.Error("a redriven event must be delivered")
	}
	if audited := harness.Value[int](env, `SELECT count(*)::int FROM audit_logs WHERE action = 'outbox.redriven' AND entity_id = $1`, poison); audited != 1 {
		t.Errorf("audited = %d", audited)
	}
}
