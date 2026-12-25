// Package concurrency proves the AGENTS.md section 16 guarantees with parallel
// requests against real PostgreSQL locks and constraints.
package concurrency

import (
	"fmt"
	"net/http"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/safrizalaji16/antrein/backend/test/harness"
)

func TestMain(m *testing.M) { os.Exit(harness.Run(m)) }

// together releases every call at once and returns the responses.
func together(count int, call func(index int) harness.Response) []harness.Response {
	responses := make([]harness.Response, count)
	start := make(chan struct{})
	var wait sync.WaitGroup
	for index := range count {
		wait.Go(func() {
			<-start
			responses[index] = call(index)
		})
	}
	close(start)
	wait.Wait()
	return responses
}

func count(responses []harness.Response, status int, code string) int {
	total := 0
	for _, response := range responses {
		if response.Status == status && response.Code() == code {
			total++
		}
	}
	return total
}

func TestFinalCapacitySlotHasOneWinner(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	env.Exec(`UPDATE services SET daily_capacity = 5 WHERE id = $1`, service)
	for person := range 4 {
		env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), person)).OK(t)
	}
	responses := together(30, func(index int) harness.Response {
		return env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), 100+index))
	})
	if won, lost := count(responses, http.StatusCreated, ""), count(responses, http.StatusConflict, "QUEUE_CAPACITY_FULL"); won != 1 || lost != 29 {
		t.Fatalf("won = %d, lost = %d", won, lost)
	}
	if total := harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets`); total != 5 {
		t.Errorf("tickets = %d", total)
	}
}

func TestOnlineAndWalkInNumbersNeverCollide(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	officers := []*harness.Client{env.Login("petugas1.jkt"), env.Login("petugas2.jkt")}
	const total = 40
	responses := together(total, func(index int) harness.Response {
		body := harness.Booking(service, env.Today(), index)
		if index%2 == 0 {
			return env.Anonymous().Post("/api/v1/queues", body)
		}
		return officers[index%len(officers)].Post("/api/v1/staff/queues", body)
	})
	if created := count(responses, http.StatusCreated, ""); created != total {
		t.Fatalf("created = %d: %s", created, responses[0].Body)
	}
	numbers := harness.Value[[]int32](env, `SELECT array_agg(queue_sequence ORDER BY queue_sequence) FROM queue_tickets`)
	for index, number := range numbers {
		if int(number) != index+1 {
			t.Fatalf("sequence has a gap or duplicate at %d: %v", index, numbers)
		}
	}
	if sources := harness.Value[int](env, `SELECT count(DISTINCT source)::int FROM queue_tickets`); sources != 2 {
		t.Errorf("sources = %d", sources)
	}
}

func TestCallNextClaimsEachTicketOnce(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service, organizer := env.Service("JKT", "CS"), env.Login("petugas1.jkt")
	const officers = 8
	clients := make([]*harness.Client, officers)
	for index := range officers {
		number, login := 10+index, fmt.Sprintf("petugas-uji-%d", index)
		env.Exec(`INSERT INTO counters (id, location_id, number, name) SELECT uuidv7(), id, $1, 'Loket ' || $1::int FROM locations WHERE code = 'JKT'`, number)
		env.Exec(`INSERT INTO counter_services (counter_id, service_id, location_id) SELECT id, $2, location_id FROM counters WHERE number = $1`, number, service)
		env.Exec(`INSERT INTO users (id, organization_id, role_id, name, login, password_hash)
			SELECT uuidv7(), organization_id, role_id, 'Petugas Uji', $1, password_hash FROM users WHERE login = 'petugas1.jkt'`, login)
		env.Exec(`INSERT INTO user_locations (user_id, location_id) SELECT u.id, l.id FROM users u, locations l WHERE u.login = $1 AND l.code = 'JKT'`, login)
		clients[index] = env.Login(login)
		clients[index].OpenCounter(number)
	}

	// One ready ticket, eight officers: exactly one call succeeds.
	organizer.WalkIn(service, 0)
	responses := together(officers, func(index int) harness.Response { return clients[index].Post("/api/v1/staff/queues/next", nil) })
	if won, empty := count(responses, http.StatusOK, ""), count(responses, http.StatusNoContent, ""); won != 1 || empty != officers-1 {
		t.Fatalf("won = %d, empty = %d", won, empty)
	}

	// Enough tickets for the others: each gets a different one, in FIFO order.
	for person := range officers - 1 {
		organizer.WalkIn(service, 1+person)
	}
	responses = together(officers, func(index int) harness.Response { return clients[index].Post("/api/v1/staff/queues/next", nil) })
	numbers := []string{}
	for _, response := range responses {
		if response.Status == http.StatusOK {
			numbers = append(numbers, harness.Decode[harness.Ticket](t, response).QueueNumber)
		}
	}
	slices.Sort(numbers)
	if len(numbers) != officers-1 || len(slices.Compact(numbers)) != officers-1 || numbers[0] != "CS-002" {
		t.Fatalf("numbers = %v", numbers)
	}
	if calls := harness.Value[int](env, `SELECT count(*)::int FROM queue_calls`); calls != officers {
		t.Errorf("calls = %d", calls)
	}
}

func TestSimultaneousRetriesShareOneResult(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	responses := together(12, func(int) harness.Response {
		return env.Anonymous().PostKey("/api/v1/queues", "kunci-serentak", harness.Booking(service, env.Today(), 1))
	})
	for _, response := range responses {
		if response.Status != http.StatusCreated || string(response.Body) != string(responses[0].Body) {
			t.Fatalf("retry differs: %d %s", response.Status, response.Body)
		}
	}
	if total := harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets`); total != 1 {
		t.Errorf("tickets = %d", total)
	}
}

func TestSamePhoneHasOneActiveTicket(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service, other := env.Service("JKT", "CS"), env.Service("JKT", "KS")
	env.Exec(`UPDATE locations SET allow_multi_service_tickets = false`)
	responses := together(16, func(index int) harness.Response {
		target := service
		if index%2 == 1 {
			target = other
		}
		return env.Anonymous().Post("/api/v1/queues", harness.Booking(target, env.Today(), 1))
	})
	if won := count(responses, http.StatusCreated, ""); won != 1 {
		t.Fatalf("one phone received %d active tickets", won)
	}
}

func TestCounterSessionsNeverOverlap(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	clients := []*harness.Client{env.Login("petugas1.jkt"), env.Login("petugas2.jkt")}
	counter := env.Counter("JKT", 1)
	responses := together(12, func(index int) harness.Response {
		return clients[index%2].Post("/api/v1/staff/counter-sessions", map[string]string{"counterId": counter})
	})
	if won := count(responses, http.StatusCreated, ""); won != 1 {
		t.Fatalf("%d sessions opened: %s", won, responses[0].Body)
	}
	if active := harness.Value[int](env, `SELECT count(*)::int FROM counter_sessions WHERE status = 'ACTIVE'`); active != 1 {
		t.Errorf("active sessions = %d", active)
	}
}

func TestCancelAndCallHaveOneOutcome(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service, officer := env.Service("JKT", "CS"), env.Login("petugas1.jkt")
	officer.OpenCounter(1)
	for round := range 10 {
		issued := officer.WalkIn(service, round)
		responses := together(2, func(index int) harness.Response {
			if index == 0 {
				return officer.Post("/api/v1/staff/queues/next", nil)
			}
			return env.Anonymous().Post("/api/v1/queues/"+issued.PublicID+"/cancel", map[string]bool{"confirm": true})
		})
		status := env.Status(issued.Ticket.ID)
		called, cancelled := responses[0].Status == http.StatusOK, responses[1].Status == http.StatusOK
		if called == cancelled || (called && status != "CALLED") || (cancelled && status != "CANCELLED") {
			t.Fatalf("round %d: call %d, cancel %d, status %s", round, responses[0].Status, responses[1].Status, status)
		}
		if called {
			officer.Act(issued.Ticket.ID, "serve", nil).OK(t)
			officer.Act(issued.Ticket.ID, "complete", nil).OK(t)
		}
	}
}

func TestWorkersDoNotRepeatWork(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	env.Login("petugas1.jkt").OpenCounter(1)
	for person := range 12 {
		env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), person)).OK(t)
	}
	env.Clock.Set(time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC))
	var wait sync.WaitGroup
	for range 4 {
		wait.Go(func() {
			for range 3 {
				if _, err := env.Worker.Queues.CloseDeadlines(t.Context()); err != nil {
					t.Error(err)
				}
				if _, err := env.Worker.Dispatcher.Run(t.Context()); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wait.Wait()
	env.Dispatch()
	if settled := harness.Value[int](env, `SELECT count(*)::int FROM queue_events WHERE event_type = 'queue.no_show'`); settled != 12 {
		t.Errorf("no-show events = %d", settled)
	}
	if duplicates := harness.Value[int](env, `SELECT count(*)::int FROM (SELECT outbox_id, scope FROM realtime_events GROUP BY 1, 2 HAVING count(*) > 1) d`); duplicates != 0 {
		t.Errorf("duplicate hints = %d", duplicates)
	}
	if pending := harness.Value[int](env, `SELECT count(*)::int FROM outbox_events WHERE published_at IS NULL`); pending != 0 {
		t.Errorf("pending = %d", pending)
	}
}
