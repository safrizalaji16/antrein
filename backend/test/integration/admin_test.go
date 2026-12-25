package integration

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/safrizalaji16/antrein/backend/test/harness"
)

type identified struct {
	ID string `json:"id"`
}

func TestAdministrationFlow(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	admin := env.Login("admin")
	place := map[string]any{"code": "BDG", "name": "Kantor Bandung", "address": "Jl. Contoh 3", "timezone": "Asia/Jakarta", "contact": "", "arrivalInstructions": "", "allowMultiServiceTickets": false, "displayRecentLimit": 6, "status": "ACTIVE"}
	location := harness.Decode[identified](t, admin.Post("/api/v1/admin/locations", place)).ID
	admin.Post("/api/v1/admin/locations", place).Fails(t, 409, "LOCATION_CODE_ALREADY_EXISTS")
	offering := map[string]any{"locationId": location, "code": "UMUM", "prefix": "UM", "name": "Umum", "expectedDurationMinutes": 10, "dailyCapacity": 2, "bookingHorizonDays": 7,
		"registrationCutoffMinutes": 30, "checkInOpensBeforeMinutes": 60, "arrivalToleranceMinutes": 15, "fields": []any{}, "status": "ACTIVE", "description": "", "requirements": ""}
	service := harness.Decode[identified](t, admin.Post("/api/v1/admin/services", offering)).ID
	book := func(person int, date string) harness.Response {
		return env.Anonymous().Post("/api/v1/queues", harness.Booking(service, date, person))
	}
	book(1, env.Today()).Fails(t, 409, "SERVICE_CLOSED") // no schedule yet
	days := []map[string]any{}
	for weekday := 1; weekday <= 5; weekday++ {
		days = append(days, map[string]any{"weekday": weekday, "startTime": "07:00", "endTime": "16:00", "capacity": nil})
	}
	admin.Put("/api/v1/admin/services/"+service+"/schedule", map[string]any{"days": days}).OK(t)
	issued := harness.Decode[harness.Issued](t, book(1, env.Today()))
	if issued.Ticket.QueueNumber != "UM-001" {
		t.Errorf("number = %s", issued.Ticket.QueueNumber)
	}
	book(2, "2026-12-12").Fails(t, 409, "SERVICE_CLOSED") // Saturday
	book(3, env.Today()).OK(t)

	// Capacity can never drop below tickets already issued, and the prefix is
	// frozen while active tickets carry it.
	offering["dailyCapacity"] = 1
	admin.Put("/api/v1/admin/services/"+service, offering).Fails(t, 409, "CAPACITY_BELOW_CONSUMED")
	offering["dailyCapacity"], offering["prefix"] = 5, "XX"
	admin.Put("/api/v1/admin/services/"+service, offering).Fails(t, 409, "SERVICE_PREFIX_IN_USE")
	offering["prefix"] = "UM"
	admin.Put("/api/v1/admin/services/"+service, offering).OK(t)

	counter := harness.Decode[identified](t, admin.Post("/api/v1/admin/counters", map[string]any{"locationId": location, "number": 1, "name": "Loket 1", "status": "ACTIVE", "serviceIds": []string{service}})).ID
	admin.Put("/api/v1/admin/counters/"+counter, map[string]any{"locationId": location, "number": 1, "name": "Loket Depan", "status": "INACTIVE", "serviceIds": []string{service}}).OK(t)
	admin.Post("/api/v1/admin/counters", map[string]any{"locationId": location, "number": 1, "name": "Kembar", "status": "ACTIVE", "serviceIds": []string{service}}).Fails(t, 409, "COUNTER_NUMBER_ALREADY_EXISTS")

	audited := harness.Value[int](env, `SELECT count(DISTINCT action)::int FROM audit_logs WHERE location_id = $1 AND actor_type = 'user'`, location)
	if audited < 5 {
		t.Errorf("only %d kinds of configuration change were audited", audited)
	}
	var page struct {
		Data []struct {
			Action string         `json:"action"`
			After  map[string]any `json:"after"`
		} `json:"data"`
	}
	if err := json.Unmarshal(admin.Get("/api/v1/audit-logs?locationId="+location+"&pageSize=5").OK(t).Body, &page); err != nil || len(page.Data) != 5 {
		t.Fatalf("audit page = %d, err = %v", len(page.Data), err)
	}
}

func TestDateExceptions(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	location, service := env.Location("JKT"), env.Service("JKT", "CS")
	admin, supervisor := env.Login("admin"), env.Login("supervisor.jkt")
	exception := func(kind string, extra map[string]any) map[string]any {
		body := map[string]any{"locationId": location, "serviceId": service, "date": "2026-12-08", "kind": kind, "publicNote": "", "reason": "PUBLIC_HOLIDAY"}
		for key, value := range extra {
			body[key] = value
		}
		return body
	}
	env.Anonymous().Post("/api/v1/queues", harness.Booking(service, "2026-12-08", 1)).OK(t)

	// A supervisor may tighten a date but never loosen it.
	supervisor.Post("/api/v1/admin/holidays", exception("OVERRIDE", map[string]any{"startTime": "06:00", "endTime": "22:00"})).Fails(t, 403, "ONLY_TIGHTEN_ALLOWED")
	tightened := harness.Decode[struct {
		ID              string `json:"id"`
		AffectedTickets int    `json:"affectedTickets"`
	}](t, supervisor.Post("/api/v1/admin/holidays", exception("CLOSED", map[string]any{"publicNote": "Libur bersama"})))
	if tightened.AffectedTickets != 1 {
		t.Errorf("affected = %d", tightened.AffectedTickets)
	}
	env.Anonymous().Post("/api/v1/queues", harness.Booking(service, "2026-12-08", 2)).Fails(t, 409, "SERVICE_CLOSED")
	supervisor.Post("/api/v1/admin/holidays", exception("CLOSED", nil)).Fails(t, 409, "EXCEPTION_ALREADY_EXISTS")
	if body := string(env.Anonymous().Get("/api/v1/services/" + service + "/availability").OK(t).Body); !strings.Contains(body, "Libur bersama") {
		t.Errorf("the public note must be visible: %s", body)
	}
	supervisor.Delete("/api/v1/admin/holidays/" + tightened.ID).OK(t)
	env.Anonymous().Post("/api/v1/queues", harness.Booking(service, "2026-12-08", 2)).OK(t)

	override := harness.Decode[identified](t, admin.Post("/api/v1/admin/holidays", exception("OVERRIDE", map[string]any{"startTime": "09:00", "endTime": "12:00", "capacity": 3}))).ID
	env.Anonymous().Post("/api/v1/queues", harness.Booking(service, "2026-12-08", 3)).OK(t)
	env.Anonymous().Post("/api/v1/queues", harness.Booking(service, "2026-12-08", 4)).Fails(t, 409, "QUEUE_CAPACITY_FULL")
	supervisor.Delete("/api/v1/admin/holidays/"+override).Fails(t, 403, "FORBIDDEN")
	admin.Delete("/api/v1/admin/holidays/" + override).OK(t)
}

func TestReportsAndExport(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service, location := env.Service("JKT", "CS"), env.Location("JKT")
	officer, supervisor := env.Login("petugas1.jkt"), env.Login("supervisor.jkt")
	officer.OpenCounter(1)
	for person := range 3 {
		officer.WalkIn(service, person)
		env.Clock.Advance(2 * time.Minute)
		ticket := officer.Next()
		officer.Act(ticket.ID, "serve", nil).OK(t)
		env.Clock.Advance(time.Duration(4+person) * time.Minute)
		officer.Act(ticket.ID, "complete", nil).OK(t)
	}
	cancelled := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 9)))
	env.Anonymous().Post("/api/v1/queues/"+cancelled.PublicID+"/cancel", map[string]bool{"confirm": true}).OK(t)

	type measures struct {
		Created              int      `json:"created"`
		Online               int      `json:"online"`
		WalkIn               int      `json:"walkIn"`
		Completed            int      `json:"completed"`
		Cancelled            int      `json:"cancelled"`
		AverageWaitSeconds   *int     `json:"averageWaitSeconds"`
		MedianServiceSeconds *int     `json:"medianServiceSeconds"`
		MedianEstimateError  *int     `json:"medianEstimateErrorSeconds"`
		Capacity             int      `json:"capacity"`
		Consumed             int      `json:"consumed"`
		NoShowRate           *float64 `json:"noShowRate"`
	}
	type report struct {
		Summary  measures                                  `json:"summary"`
		Days     []measures                                `json:"days"`
		Services []measures                                `json:"services"`
		Hours    []struct{ Hour, Registered, Arrived int } `json:"hours"`
		Officers []struct {
			OfficerName string `json:"officerName"`
			Calls       int    `json:"calls"`
			Completed   int    `json:"completed"`
		} `json:"officers"`
	}
	path := fmt.Sprintf("?from=%s&to=%s&locationId=%s", env.Today(), env.Today(), location)
	result := harness.Decode[report](t, supervisor.Get("/api/v1/reports/queues"+path))
	summary := result.Summary
	if summary.Created != 4 || summary.Online != 1 || summary.WalkIn != 3 || summary.Completed != 3 || summary.Cancelled != 1 || summary.Consumed != 3 || summary.Capacity != 120 {
		t.Errorf("summary = %+v", summary)
	}
	if summary.AverageWaitSeconds == nil || *summary.AverageWaitSeconds != 120 || summary.MedianServiceSeconds == nil || *summary.MedianServiceSeconds != 300 || summary.NoShowRate == nil || *summary.NoShowRate != 0 {
		t.Errorf("durations = %v %v %v", summary.AverageWaitSeconds, summary.MedianServiceSeconds, summary.NoShowRate)
	}
	// Nobody waited ahead, so check-in promised an immediate call that came two minutes later.
	if summary.MedianEstimateError == nil || *summary.MedianEstimateError != 120 {
		t.Errorf("estimate error = %v", summary.MedianEstimateError)
	}
	if len(result.Days) != 1 || len(result.Services) != 1 || result.Services[0].Capacity != 120 || len(result.Hours) != 1 || result.Hours[0].Hour != 8 {
		t.Errorf("groups = %+v", result)
	}
	if len(result.Officers) != 1 || result.Officers[0].Calls != 3 || result.Officers[0].Completed != 3 {
		t.Errorf("officers = %+v", result.Officers)
	}
	if own := harness.Decode[report](t, officer.Get("/api/v1/reports/queues"+path)); own.Summary.Completed != 3 || own.Summary.Created != 3 {
		t.Errorf("own = %+v", own.Summary)
	}
	if other := harness.Decode[report](t, env.Login("petugas2.jkt").Get("/api/v1/reports/queues"+path)); other.Summary.Created != 0 {
		t.Errorf("another officer sees %+v", other.Summary)
	}
	officer.Get("/api/v1/reports/queues.csv"+path).Fails(t, 403, "FORBIDDEN")

	export := supervisor.Get("/api/v1/reports/queues.csv" + path).OK(t)
	if !strings.HasPrefix(export.Header.Get("Content-Type"), "text/csv") || !strings.Contains(string(export.Body), "Layanan Pelanggan,4,1,3,3,1") {
		t.Errorf("csv = %s", export.Body)
	}
	if strings.Contains(string(export.Body), "Pelanggan Contoh") {
		t.Error("an export must not contain customer names")
	}
	if count := harness.Value[int](env, `SELECT count(*)::int FROM audit_logs WHERE action = 'report.exported'`); count != 1 {
		t.Errorf("exports audited = %d", count)
	}
}
