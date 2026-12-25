package integration

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/safrizalaji16/antrein/backend/test/harness"
)

func TestBookingToCompletion(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	customer := env.Anonymous()

	catalog := harness.Decode[struct {
		Services []struct {
			ID    string `json:"id"`
			Dates []struct {
				Date      string `json:"date"`
				State     string `json:"state"`
				Remaining int    `json:"remaining"`
			} `json:"dates"`
		} `json:"services"`
	}](t, customer.Get("/api/v1/locations/JKT/services"))
	if len(catalog.Services) != 3 || len(catalog.Services[0].Dates) != 7 || catalog.Services[0].Dates[0].Date != "2026-12-07" {
		t.Fatalf("catalog = %+v", catalog)
	}

	issued := harness.Decode[harness.Issued](t, customer.Post("/api/v1/queues", harness.Booking(service, env.Today(), 1)))
	if issued.Ticket.QueueNumber != "CS-001" || issued.Ticket.Status != "BOOKED" || len(issued.PublicID) < 43 {
		t.Fatalf("issued = %+v", issued)
	}
	if issued.Ticket.Queue.EstimatedCallAt != nil || !slices.Contains(issued.Ticket.Queue.Flags, "NO_ACTIVE_COUNTER") {
		t.Errorf("without counters the estimate must be unavailable: %+v", issued.Ticket.Queue)
	}
	link := "/api/v1/queues/" + issued.PublicID

	officer := env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	officer.Post("/api/v1/staff/queues/next", nil).OK(t) // 204: a booked ticket is not callable
	if env.Status(ticketID(env, issued)) != "BOOKED" {
		t.Fatal("call next must ignore tickets that have not checked in")
	}

	challenge := harness.Decode[struct {
		Value string `json:"challenge"`
	}](t, officer.Get("/api/v1/staff/locations/"+env.Location("JKT")+"/check-in-challenge")).Value
	checked := harness.Decode[harness.Ticket](t, customer.Post(link+"/check-in", map[string]string{"challenge": challenge}))
	if checked.Status != "CHECKED_IN" || checked.Queue.Ahead != 0 {
		t.Fatalf("checked in = %+v", checked)
	}

	called := officer.Next()
	if called.QueueNumber != "CS-001" || called.Status != "CALLED" || called.Counter.Number != 1 {
		t.Fatalf("called = %+v", called)
	}
	customer.Post(link+"/cancel", map[string]bool{"confirm": true}).Fails(t, 409, "CANCELLATION_NOT_ALLOWED")
	seen := harness.Decode[harness.Ticket](t, customer.Get(link))
	if seen.Status != "CALLED" || seen.Call.CounterNumber != 1 || seen.CanCancel {
		t.Fatalf("customer view = %+v", seen)
	}

	officer.Act(called.ID, "serve", nil).OK(t)
	env.Clock.Advance(7 * time.Minute)
	done := harness.Decode[harness.Ticket](t, officer.Act(called.ID, "complete", map[string]string{"internalNote": "Perubahan alamat selesai"}))
	if done.Status != "COMPLETED" || len(done.Actions) != 0 {
		t.Fatalf("done = %+v", done)
	}
	officer.Act(called.ID, "serve", nil).Fails(t, 409, "INVALID_QUEUE_TRANSITION")

	history := harness.Value[[]string](env, `SELECT array_agg(event_type ORDER BY occurred_at, id) FROM queue_events WHERE ticket_id = $1`, called.ID)
	if strings.Join(history, " ") != "queue.created queue.checked_in queue.called queue.serving queue.completed" {
		t.Errorf("history = %v", history)
	}
	if note := harness.Value[[]byte](env, `SELECT internal_note_ct FROM queue_tickets WHERE id = $1`, called.ID); strings.Contains(string(note), "alamat") {
		t.Error("the internal note must be encrypted at rest")
	}
}

func ticketID(env *harness.Env, issued harness.Issued) string {
	return harness.Value[string](env, `SELECT id::text FROM queue_tickets WHERE queue_number = $1 AND service_date = $2::text::date`, issued.Ticket.QueueNumber, issued.Ticket.VisitDate)
}

func TestPublicResponsesNeverExposeIdentity(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	body := harness.Booking(service, env.Today(), 7)
	body["fullName"] = "Rahasia Sekali"
	issued := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", body))
	officer := env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	id := ticketID(env, issued)
	officer.Act(id, "check-in", map[string]string{"reason": "STAFF_ASSISTANCE"}).OK(t)
	officer.Next()
	env.Dispatch()

	for _, path := range []string{"/api/v1/queues/" + issued.PublicID, "/api/v1/displays/JKT", "/api/v1/locations/JKT/services", "/api/v1/locations"} {
		response := env.Anonymous().Get(path).OK(t)
		for _, secret := range []string{"Rahasia", "81200000007", "0007", id} {
			if strings.Contains(string(response.Body), secret) {
				t.Errorf("%s exposes %q: %s", path, secret, response.Body)
			}
		}
	}
	detail := harness.Decode[harness.Ticket](t, officer.Get("/api/v1/staff/queues/"+id))
	if detail.CustomerAlias != "Rahasia S." || !strings.HasSuffix(detail.MaskedPhone, "0007") || strings.Contains(detail.MaskedPhone, "812") {
		t.Errorf("staff see %q %q", detail.CustomerAlias, detail.MaskedPhone)
	}

	// Nothing readable reaches storage, the outbox, the audit trail, or logs.
	stored := harness.Value[string](env, `
		SELECT concat((SELECT string_agg(to_jsonb(t)::text, ' ') FROM queue_tickets t), (SELECT string_agg(to_jsonb(o)::text, ' ') FROM outbox_events o),
			(SELECT string_agg(to_jsonb(a)::text, ' ') FROM audit_logs a), (SELECT string_agg(to_jsonb(r)::text, ' ') FROM realtime_events r))`)
	for _, secret := range []string{"Rahasia", "81200000007", issued.PublicID} {
		if strings.Contains(stored, secret) {
			t.Errorf("%q is stored in the clear", secret)
		}
		if strings.Contains(env.Logs.String(), secret) {
			t.Errorf("%q is logged", secret)
		}
	}
}

func TestRegistrationRules(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service, other := env.Service("JKT", "CS"), env.Service("JKT", "KS")
	client := env.Anonymous()
	book := func(change func(map[string]any)) harness.Response {
		body := harness.Booking(service, env.Today(), 1)
		change(body)
		return client.Post("/api/v1/queues", body)
	}
	book(func(b map[string]any) { b["consent"] = false }).Fails(t, 422, "VALIDATION_ERROR")
	book(func(b map[string]any) { b["phone"] = "123" }).Fails(t, 422, "VALIDATION_ERROR")
	book(func(b map[string]any) { b["fullName"] = "" }).Fails(t, 422, "VALIDATION_ERROR")
	book(func(b map[string]any) { b["visitDate"] = "2026-12-06" }).Fails(t, 409, "OUTSIDE_BOOKING_WINDOW")
	book(func(b map[string]any) { b["visitDate"] = "2026-12-14" }).Fails(t, 409, "OUTSIDE_BOOKING_WINDOW")
	book(func(map[string]any) {}).OK(t)
	book(func(b map[string]any) { b["phone"] = "+62 812-0000-0001" }).Fails(t, 409, "DUPLICATE_ACTIVE_TICKET")
	book(func(b map[string]any) { b["visitDate"] = "2026-12-08" }).OK(t)
	book(func(b map[string]any) { b["serviceId"] = other }).OK(t) // this location allows it

	env.Exec(`UPDATE locations SET allow_multi_service_tickets = false`)
	book(func(b map[string]any) { b["serviceId"] = other; b["visitDate"] = "2026-12-08" }).Fails(t, 409, "ACTIVE_TICKET_OTHER_SERVICE")

	consult := env.Service("JKT", "KO")
	body := harness.Booking(consult, env.Today(), 9)
	client.Post("/api/v1/queues", body).Fails(t, 422, "VALIDATION_ERROR")
	body["fields"] = map[string]any{"topik": "Bukan pilihan"}
	client.Post("/api/v1/queues", body).Fails(t, 422, "VALIDATION_ERROR")
	body["fields"] = map[string]any{"topik": "Lainnya"}
	client.Post("/api/v1/queues", body).OK(t)

	// The cutoff itself is already closed: 21:00 minus 30 minutes.
	env.Clock.Set(time.Date(2026, 12, 7, 13, 29, 59, 0, time.UTC))
	book(func(b map[string]any) { b["phone"] = "081299990001" }).OK(t)
	env.Clock.Set(time.Date(2026, 12, 7, 13, 30, 0, 0, time.UTC))
	book(func(b map[string]any) { b["phone"] = "081299990002" }).Fails(t, 409, "REGISTRATION_CLOSED")
}

func TestSequenceResetsByLocationDate(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("DPS", "CS")
	number := func(date string, person int) string {
		return harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, date, person))).Ticket.QueueNumber
	}
	// 16:30 UTC on 7 December is already 8 December in Denpasar (UTC+8).
	env.Clock.Set(time.Date(2026, 12, 7, 16, 30, 0, 0, time.UTC))
	if got := number("2026-12-08", 1); got != "CS-001" {
		t.Errorf("first = %s", got)
	}
	if got := number("2026-12-08", 2); got != "CS-002" {
		t.Errorf("second = %s", got)
	}
	if got := number("2026-12-09", 3); got != "CS-001" {
		t.Errorf("next date = %s", got)
	}
	env.Anonymous().Post("/api/v1/queues", harness.Booking(service, "2026-12-07", 4)).Fails(t, 409, "OUTSIDE_BOOKING_WINDOW")
}

func TestOnlineAndWalkInShareSequenceAndCapacity(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	env.Exec(`UPDATE services SET daily_capacity = 3 WHERE id = $1`, service)
	online := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 1)))
	officer := env.Login("petugas1.jkt")
	walkIn := officer.WalkIn(service, 2)
	if online.Ticket.QueueNumber != "CS-001" || walkIn.Ticket.QueueNumber != "CS-002" || walkIn.Ticket.Source != "WALK_IN" {
		t.Fatalf("numbers = %s %s", online.Ticket.QueueNumber, walkIn.Ticket.QueueNumber)
	}
	third := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 3)))
	env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 4)).Fails(t, 409, "QUEUE_CAPACITY_FULL")

	// Cancelling while registration is open returns the seat but not the number.
	env.Anonymous().Post("/api/v1/queues/"+third.PublicID+"/cancel", map[string]bool{"confirm": true}).OK(t)
	replacement := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 5)))
	if replacement.Ticket.QueueNumber != "CS-004" {
		t.Errorf("replacement = %s", replacement.Ticket.QueueNumber)
	}
	env.Clock.Set(time.Date(2026, 12, 7, 13, 45, 0, 0, time.UTC))
	env.Anonymous().Post("/api/v1/queues/"+replacement.PublicID+"/cancel", map[string]bool{"confirm": true}).OK(t)
	if released := harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets WHERE capacity_released_at IS NOT NULL`); released != 1 {
		t.Errorf("after the cutoff a cancellation must keep its capacity; released = %d", released)
	}
}

func TestIdempotentReplay(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	client := env.Anonymous()
	body := harness.Booking(service, env.Today(), 1)
	first := client.PostKey("/api/v1/queues", "kunci-pemesanan-1", body).OK(t)
	second := client.PostKey("/api/v1/queues", "kunci-pemesanan-1", body).OK(t)
	if string(first.Body) != string(second.Body) {
		t.Errorf("replay differs:\n%s\n%s", first.Body, second.Body)
	}
	body["fullName"] = "Orang Lain"
	client.PostKey("/api/v1/queues", "kunci-pemesanan-1", body).Fails(t, 409, "IDEMPOTENCY_CONFLICT")
	if count := harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets`); count != 1 {
		t.Errorf("tickets = %d", count)
	}
	if stored := harness.Value[string](env, `SELECT encode(response, 'escape') FROM idempotency_keys LIMIT 1`); strings.Contains(stored, "publicId") {
		t.Error("stored responses must be encrypted")
	}

	officer := env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	officer.WalkIn(service, 2)
	officer.WalkIn(service, 3)
	one := harness.Decode[harness.Ticket](t, officer.PostKey("/api/v1/staff/queues/next", "kunci-panggil-1", nil))
	two := harness.Decode[harness.Ticket](t, officer.PostKey("/api/v1/staff/queues/next", "kunci-panggil-1", nil))
	if one.ID != two.ID || two.Status != "CALLED" {
		t.Errorf("a retried call-next must return the same ticket: %s %s", one.ID, two.ID)
	}
	officer.Post("/api/v1/staff/queues/next", nil).Fails(t, 409, "COUNTER_NOT_AVAILABLE")
}

func TestCheckInProofAndWindow(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	env.Login("petugas1.jkt").OpenCounter(1)
	// Ten people ahead at eight minutes each puts the estimate at 09:20.
	for person := range 10 {
		env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 100+person)).OK(t)
	}
	issued := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 1)))
	if want := time.Date(2026, 12, 7, 1, 20, 0, 0, time.UTC); !issued.Ticket.CheckIn.OpensAt.Equal(want) {
		t.Errorf("opens at %s, want %s", issued.Ticket.CheckIn.OpensAt, want)
	}
	if want := time.Date(2026, 12, 7, 2, 35, 0, 0, time.UTC); !issued.Ticket.CheckIn.DeadlineAt.Equal(want) {
		t.Errorf("deadline %s, want %s", issued.Ticket.CheckIn.DeadlineAt, want)
	}
	challenge := func(location string, login string) string {
		return harness.Decode[struct {
			Value string `json:"challenge"`
		}](t, env.Login(login).Get("/api/v1/staff/locations/"+env.Location(location)+"/check-in-challenge")).Value
	}
	attempt := func(value string) harness.Response {
		return env.Anonymous().Post("/api/v1/queues/"+issued.PublicID+"/check-in", map[string]string{"challenge": value})
	}
	fresh := challenge("JKT", "petugas1.jkt")
	attempt(fresh).Fails(t, 409, "CHECK_IN_WINDOW_NOT_OPEN")
	attempt("palsu").Fails(t, 422, "CHECK_IN_QR_INVALID")
	attempt(fresh+"x").Fails(t, 422, "CHECK_IN_QR_INVALID")
	attempt(challenge("DPS", "petugas1.dps")).Fails(t, 409, "CHECK_IN_QR_WRONG_LOCATION")
	env.Clock.Set(time.Date(2026, 12, 7, 1, 20, 0, 0, time.UTC))
	attempt(fresh).Fails(t, 409, "CHECK_IN_QR_EXPIRED")
	fresh = challenge("JKT", "petugas1.jkt")
	attempt(fresh).OK(t)
	attempt(fresh).Fails(t, 409, "ALREADY_CHECKED_IN")
	env.Login("petugas1.jkt").Get("/api/v1/staff/locations/"+env.Location("DPS")+"/check-in-challenge").Fails(t, 404, "RESOURCE_NOT_FOUND")
}

func TestRecallSkipRestoreAndNoShow(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	officer := env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	officer.WalkIn(service, 1)
	ticket := officer.Next()
	unanswered := map[string]string{"reason": "UNANSWERED_AFTER_THREE_CALLS"}

	officer.Act(ticket.ID, "recall", nil).Fails(t, 409, "RECALL_TOO_SOON")
	officer.Act(ticket.ID, "skip", unanswered).Fails(t, 409, "SKIP_TOO_EARLY")
	for range 2 {
		env.Clock.Advance(time.Minute)
		officer.Act(ticket.ID, "recall", nil).OK(t)
	}
	env.Clock.Advance(time.Minute)
	officer.Act(ticket.ID, "recall", nil).Fails(t, 409, "RECALL_LIMIT_REACHED")
	officer.Act(ticket.ID, "no-show", map[string]string{"reason": "UNANSWERED_AFTER_RESTORE"}).Fails(t, 409, "NO_SHOW_NOT_ALLOWED")
	officer.Act(ticket.ID, "skip", nil).Fails(t, 422, "VALIDATION_ERROR")
	skipped := harness.Decode[harness.Ticket](t, officer.Act(ticket.ID, "skip", unanswered))
	if skipped.Status != "SKIPPED" || skipped.RestoreUntil == nil {
		t.Fatalf("skipped = %+v", skipped)
	}

	env.Clock.Advance(14 * time.Minute)
	restored := harness.Decode[harness.Ticket](t, officer.Act(ticket.ID, "restore", map[string]string{"reason": "CUSTOMER_RETURNED"}))
	if restored.Status != "CALLED" {
		t.Fatalf("restored = %+v", restored)
	}
	env.Clock.Advance(time.Minute)
	officer.Act(ticket.ID, "recall", nil).OK(t)
	officer.Act(ticket.ID, "skip", unanswered).Fails(t, 409, "SKIP_AFTER_RESTORE")
	env.Clock.Advance(time.Minute)
	missed := harness.Decode[harness.Ticket](t, officer.Act(ticket.ID, "no-show", map[string]string{"reason": "UNANSWERED_AFTER_RESTORE"}))
	if missed.Status != "NO_SHOW" {
		t.Fatalf("missed = %+v", missed)
	}
	if calls := harness.Value[int](env, `SELECT count(*)::int FROM queue_calls WHERE ticket_id = $1`, ticket.ID); calls != 5 {
		t.Errorf("calls = %d", calls)
	}
}

func TestWorkerSettlesDeadlines(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service, idle := env.Service("JKT", "CS"), env.Service("JKT", "KO")
	client := env.Anonymous()
	late := ticketID(env, harness.Decode[harness.Issued](t, client.Post("/api/v1/queues", harness.Booking(service, env.Today(), 1))))
	body := harness.Booking(idle, env.Today(), 2)
	body["fields"] = map[string]any{"topik": "Lainnya"}
	noChance := ticketID(env, harness.Decode[harness.Issued](t, client.Post("/api/v1/queues", body)))

	officer := env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	officer.WalkIn(service, 3)
	ticket := officer.Next()
	for range 2 {
		env.Clock.Advance(time.Minute)
		officer.Act(ticket.ID, "recall", nil).OK(t)
	}
	officer.Act(ticket.ID, "skip", map[string]string{"reason": "UNANSWERED_AFTER_THREE_CALLS"}).OK(t)
	env.Clock.Advance(14 * time.Minute)
	env.Work()
	if status := env.Status(ticket.ID); status != "SKIPPED" {
		t.Fatalf("before 15 minutes = %s", status)
	}
	env.Clock.Advance(time.Minute)
	env.Work()
	if status := env.Status(ticket.ID); status != "NO_SHOW" {
		t.Fatalf("after 15 minutes = %s", status)
	}

	// The service day ends: one ticket had an open counter, the other never did.
	env.Clock.Set(time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC))
	env.Work()
	env.Work()
	if status := env.Status(late); status != "NO_SHOW" {
		t.Errorf("a missed deadline = %s", status)
	}
	if status := env.Status(noChance); status != "EXPIRED" {
		t.Errorf("no opportunity = %s", status)
	}
	if count := harness.Value[int](env, `SELECT count(*)::int FROM queue_events WHERE ticket_id = $1`, late); count != 2 {
		t.Errorf("rerunning the job must not repeat events: %d", count)
	}
}

func TestSupervisorInterventions(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	first, second := env.Login("petugas1.jkt"), env.Login("petugas2.jkt")
	supervisor := env.Login("supervisor.jkt")
	first.OpenCounter(1)
	target := second.OpenCounter(2)
	first.WalkIn(service, 1)
	first.WalkIn(service, 2)
	ticket := first.Next()

	move := map[string]string{"reason": "COUNTER_UNAVAILABLE", "targetSessionId": target}
	first.Act(ticket.ID, "reassign", move).Fails(t, 403, "FORBIDDEN")
	second.Act(ticket.ID, "serve", nil).Fails(t, 409, "TICKET_NOT_AT_THIS_COUNTER")
	moved := harness.Decode[harness.Ticket](t, supervisor.Act(ticket.ID, "reassign", move))
	if moved.Counter.Number != 2 || moved.Status != "CALLED" {
		t.Fatalf("moved = %+v", moved)
	}
	second.Act(ticket.ID, "serve", nil).OK(t)
	third := first.Next()
	supervisor.Act(third.ID, "reassign", move).Fails(t, 409, "COUNTER_NOT_AVAILABLE")

	issued := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 5)))
	id := ticketID(env, issued)
	delay := map[string]any{"reason": "CUSTOMER_DELAY_REPORTED", "minutes": 30}
	first.Act(id, "extend-deadline", delay).Fails(t, 403, "FORBIDDEN")
	extended := harness.Decode[struct {
		CheckInDeadlineAt time.Time `json:"checkInDeadlineAt"`
	}](t, supervisor.Act(id, "extend-deadline", delay))
	if got := extended.CheckInDeadlineAt.Sub(issued.Ticket.CheckIn.DeadlineAt); got != 30*time.Minute {
		t.Errorf("extended by %s", got)
	}
	supervisor.Act(id, "extend-deadline", delay).Fails(t, 409, "DEADLINE_ALREADY_EXTENDED")

	rotated := harness.Decode[harness.Issued](t, supervisor.Act(id, "rotate-token", map[string]string{"reason": "CUSTOMER_IDENTITY_VERIFIED"}))
	env.Anonymous().Get("/api/v1/queues/"+issued.PublicID).Fails(t, 404, "TICKET_NOT_FOUND")
	env.Anonymous().Get("/api/v1/queues/" + rotated.PublicID).OK(t)

	supervisor.Act(id, "cancel", map[string]string{"reason": "bebas"}).Fails(t, 422, "VALIDATION_ERROR")
	supervisor.Act(id, "cancel", map[string]string{"reason": "CUSTOMER_REQUEST_CONFIRMED"}).OK(t)
	actions := harness.Value[[]string](env, `SELECT array_agg(action ORDER BY occurred_at, id) FROM audit_logs WHERE entity_id = $1 AND actor_type = 'user'`, id)
	if strings.Join(actions, " ") != "queue.deadline_extended queue.capability_rotated queue.cancelled" {
		t.Errorf("audited = %v", actions)
	}
}

func TestAlertsAndRealtimeHints(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	officer := env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	var last harness.Issued
	for person := range 4 {
		last = officer.WalkIn(service, person+1)
	}
	link := "/api/v1/queues/" + last.PublicID
	customer := env.Anonymous()
	customer.Put(link+"/notification-preference", map[string]bool{"browserEnabled": true}).OK(t)
	env.Dispatch()
	ticket := harness.Decode[harness.Ticket](t, customer.Get(link))
	if len(ticket.Alerts.Recent) != 1 || ticket.Alerts.Recent[0].Kind != "NEAR_TURN_FIVE" || !ticket.Alerts.BrowserEnabled {
		t.Fatalf("alerts = %+v", ticket.Alerts)
	}
	intent := ticket.Alerts.Recent[0].BrowserIntentID
	if intent == nil {
		t.Fatal("an opted-in ticket needs a browser intent")
	}
	customer.Post(link+"/notifications/"+*intent+"/ack", map[string]string{"outcome": "DISPLAYED"}).OK(t)
	if again := harness.Decode[harness.Ticket](t, customer.Get(link)); again.Alerts.Recent[0].BrowserIntentID != nil {
		t.Error("an acknowledged intent must not be shown twice")
	}

	officer.Next()
	env.Dispatch()
	env.Dispatch()
	env.Clock.Advance(time.Second)
	kinds := harness.Value[[]string](env, `SELECT array_agg(n.kind ORDER BY n.occurred_at, n.id) FROM notifications n JOIN queue_tickets t ON t.id = n.ticket_id WHERE t.queue_number = 'CS-004' AND n.channel = 'IN_PAGE'`)
	if strings.Join(kinds, " ") != "NEAR_TURN_FIVE NEAR_TURN_TWO" {
		t.Errorf("kinds = %v", kinds)
	}
	if pending := harness.Value[int](env, `SELECT count(*)::int FROM outbox_events WHERE published_at IS NULL`); pending != 0 {
		t.Errorf("pending events = %d", pending)
	}
	if hints := harness.Value[int](env, `SELECT count(*)::int FROM realtime_events WHERE event_type = 'display.updated'`); hints == 0 {
		t.Error("calls must reach displays")
	}
	env.Clock.Advance(6 * time.Minute)
	if _, err := env.Worker.Notifications.ExpireIntents(context.Background()); err != nil {
		t.Fatal(err)
	}
	if failed := harness.Value[int](env, `SELECT count(*)::int FROM notifications WHERE status = 'FAILED_FINAL'`); failed != 1 {
		t.Errorf("undelivered intents must be recorded: %d", failed)
	}
}
