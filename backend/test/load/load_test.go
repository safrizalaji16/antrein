// Package load measures the PRD performance floors on one machine: 1,000 active
// tickets at one location, a full retention period of history, polling customers, live streams, and officers who
// work the queue at the same time. It runs only with LOAD_TEST=1. The numbers
// describe the machine it ran on; they are not a production capacity claim.
package load

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/test/harness"
)

const (
	online   = 900
	walkIns  = 100
	history  = 89 * 1000 // one location at the PRD volume for the whole retention period
	bookers  = 50
	streams  = 100
	interval = 3 * time.Second // polling interval of ADR-0004
	period   = 20 * time.Second
	readGoal = 500 * time.Millisecond
	liveGoal = 5 * time.Second
	// The PRD sets no floor for reports. This keeps the page within its three-second goal.
	reportGoal = 2 * time.Second
)

func TestMain(m *testing.M) {
	if os.Getenv("LOAD_TEST") == "" {
		fmt.Println("skipped: set LOAD_TEST=1 to measure")
		return
	}
	os.Exit(harness.Run(m))
}

// samples collects latencies from many goroutines.
type samples struct {
	mu     sync.Mutex
	values []time.Duration
}

func (s *samples) add(value time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values = append(s.values, value)
}

func (s *samples) report(t *testing.T, name string, goal time.Duration) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.values) == 0 {
		t.Errorf("%s: no samples", name)
		return
	}
	slices.Sort(s.values)
	at := func(share float64) time.Duration { return s.values[int(share*float64(len(s.values)-1))] }
	t.Logf("%-28s n=%-6d p50=%-9v p95=%-9v p99=%-9v max=%v", name, len(s.values),
		at(.5).Round(100*time.Microsecond), at(.95).Round(100*time.Microsecond), at(.99).Round(100*time.Microsecond), at(1).Round(100*time.Microsecond))
	if goal > 0 && at(.95) > goal {
		t.Errorf("%s: p95 is over %v", name, goal)
	}
}

// inflate copies one finished ticket into the past, so that indexes and not the
// small size of a fresh table explain the results.
func inflate(t *testing.T, env *harness.Env, service string) {
	t.Helper()
	first := harness.Decode[harness.Issued](t, env.Anonymous().Post("/api/v1/queues", harness.Booking(service, env.Today(), online+walkIns)))
	env.Anonymous().Post("/api/v1/queues/"+first.PublicID+"/cancel", map[string]bool{"confirm": true}).OK(t)
	env.Exec(`
		INSERT INTO queue_tickets
		SELECT past.* FROM queue_tickets t, generate_series(1, 89) AS day, generate_series(1, $1::int / 89) AS n,
		LATERAL jsonb_populate_record(t, jsonb_build_object('id', uuidv7(), 'service_date', t.service_date - day, 'queue_sequence', n, 'status', 'COMPLETED',
			'queue_number', 'CS-' || n, 'booking_code', 'H' || n, 'public_token_digest', '\x' || encode(sha256((day || ':' || n)::text::bytea), 'hex'),
			'customer_phone_digest', '\x' || encode(sha256(n::text::bytea), 'hex'), 'booked_at', t.booked_at - make_interval(days => day), 'cancelled_at', NULL, 'capacity_released_at', NULL, 'status_reason', NULL,
			'serving_at', t.booked_at - make_interval(days => day, mins => -5), 'completed_at', t.booked_at - make_interval(days => day, mins => -12),
			'terminal_at', t.booked_at - make_interval(days => day, mins => -12))) AS past`, history)
	env.Exec(`ANALYZE`)
	t.Logf("history: %d tickets", harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets`))
}

// fullScans counts the times that PostgreSQL read the whole ticket table.
func fullScans(env *harness.Env) int {
	env.Exec(`SELECT pg_stat_force_next_flush()`)
	time.Sleep(1500 * time.Millisecond)
	return harness.Value[int](env, `SELECT seq_scan::int FROM pg_stat_user_tables WHERE relname = 'queue_tickets'`)
}

func TestDailyQueueUnderLoad(t *testing.T) {
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	env.Exec(`UPDATE services SET daily_capacity = 2000 WHERE id = $1`, service)
	inflate(t, env, service)
	scanned := fullScans(env)
	server := httptest.NewServer(env.Router)
	t.Cleanup(server.Close)
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 1000}}
	ctx, stop := context.WithCancel(context.Background())
	var background sync.WaitGroup
	defer background.Wait()
	defer stop()
	every := func(step time.Duration, work func()) {
		background.Go(func() {
			ticker := time.NewTicker(step)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					work()
				}
			}
		})
	}
	began := time.Now()
	every(20*time.Millisecond, func() { env.Clock.Set(harness.Start.Add(time.Since(began))) })
	every(500*time.Millisecond, func() { _, _ = env.Worker.Dispatcher.Run(ctx) })
	background.Go(func() { env.Hub.Run(ctx) })

	// These customers are present before a counter opens, so they are ready to be called.
	officers := []*harness.Client{env.Login("petugas1.jkt"), env.Login("petugas2.jkt")}
	for person := range walkIns {
		officers[person%2].WalkIn(service, online+person)
	}

	// Contention: every booking competes for the same service-day sequence.
	var booking samples
	links := make([]string, online)
	next := make(chan int)
	var group sync.WaitGroup
	for range bookers {
		group.Go(func() {
			for person := range next {
				body, _ := json.Marshal(harness.Booking(service, env.Today(), person))
				request, _ := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/api/v1/queues", bytes.NewReader(body))
				request.Header = http.Header{"Content-Type": {"application/json"}, "Idempotency-Key": {ids.New()}, "Origin": {"https://antrein.test"}, "Sec-Fetch-Site": {"same-origin"}}
				sent := time.Now()
				response, err := client.Do(request)
				if err != nil {
					t.Error(err)
					continue
				}
				reply, _ := io.ReadAll(response.Body)
				_ = response.Body.Close()
				booking.add(time.Since(sent))
				var issued struct{ Data harness.Issued }
				if response.StatusCode != http.StatusCreated || json.Unmarshal(reply, &issued) != nil {
					t.Errorf("booking = %d %s", response.StatusCode, reply)
				}
				links[person] = issued.Data.PublicID
			}
		})
	}
	for person := range online {
		next <- person
	}
	close(next)
	group.Wait()
	for index, officer := range officers {
		officer.OpenCounter(index + 1)
	}
	if active := harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets WHERE status IN ('BOOKED', 'CHECKED_IN')`); active != online+walkIns {
		t.Fatalf("active tickets = %d", active)
	}
	for deadline := time.Now().Add(30 * time.Second); harness.Value[int](env, `SELECT count(*)::int FROM outbox_events WHERE published_at IS NULL`) > 0; {
		if time.Now().After(deadline) {
			t.Fatal("the worker did not drain the outbox")
		}
		time.Sleep(200 * time.Millisecond)
	}

	var read, availability, display, live samples
	until := time.Now().Add(period)
	get := func(path, tag string, into *samples) string {
		request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+path, nil)
		request.Header.Set("If-None-Match", tag)
		sent := time.Now()
		response, err := client.Do(request)
		if err != nil {
			t.Error(err)
			return tag
		}
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
		into.add(time.Since(sent))
		if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusNotModified {
			t.Errorf("%s = %d", path, response.StatusCode)
		}
		return response.Header.Get("ETag")
	}
	poll := func(index, count int, path string, into *samples) {
		group.Go(func() {
			time.Sleep(interval * time.Duration(index) / time.Duration(count)) // customers do not poll in step
			tag := ""
			for time.Now().Before(until) {
				sent := time.Now()
				tag = get(path, tag, into)
				time.Sleep(interval - time.Since(sent))
			}
		})
	}
	for index, link := range links {
		poll(index, online, "/api/v1/queues/"+link, &read)
	}
	for index := range 50 {
		poll(index, 50, "/api/v1/services/"+service+"/availability?date="+env.Today(), &availability)
	}
	for index := range 10 {
		poll(index, 10, "/api/v1/displays/JKT", &display)
	}

	// A called number must reach every display through its hint and one read.
	var called sync.Map
	for range 10 {
		request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/displays/JKT/events", nil)
		response, err := client.Do(request)
		if err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("display stream: %v %v", response, err)
		}
		background.Go(func() {
			defer func() { _ = response.Body.Close() }()
			seen := map[string]bool{}
			for scanner := bufio.NewScanner(response.Body); scanner.Scan(); {
				if !strings.HasPrefix(scanner.Text(), "event: display.updated") {
					continue
				}
				request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/displays/JKT", nil)
				reply, err := client.Do(request)
				if err != nil {
					return
				}
				body, _ := io.ReadAll(reply.Body)
				_ = reply.Body.Close()
				called.Range(func(number, at any) bool {
					if key := number.(string); !seen[key] && bytes.Contains(body, []byte(`"`+key+`"`)) {
						seen[key] = true
						live.add(time.Since(at.(time.Time)))
					}
					return true
				})
			}
		})
	}
	// Further open tickets only hold their streams.
	for _, link := range links[:streams] {
		request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/queues/"+link+"/events", nil)
		if response, err := client.Do(request); err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("ticket stream: %v %v", response, err)
		} else {
			background.Go(func() { _, _ = io.Copy(io.Discard, response.Body); _ = response.Body.Close() })
		}
	}
	var calling samples
	for _, officer := range officers {
		group.Go(func() {
			for time.Now().Before(until) {
				sent := time.Now()
				ticket := officer.Next()
				calling.add(time.Since(sent))
				called.Store(ticket.QueueNumber, time.Now())
				time.Sleep(700 * time.Millisecond)
				officer.Act(ticket.ID, "serve", nil).OK(t)
				officer.Act(ticket.ID, "complete", nil).OK(t)
			}
		})
	}
	group.Wait()
	time.Sleep(time.Second)

	booking.report(t, "book (50 at once)", 0)
	read.report(t, "read ticket", readGoal)
	availability.report(t, "read availability", readGoal)
	display.report(t, "read display", readGoal)
	calling.report(t, "call next", readGoal)
	live.report(t, "call visible on display", liveGoal)

	stop()
	if scans := fullScans(env) - scanned; scans > 0 {
		t.Errorf("%d queries read the whole ticket table: an index is missing", scans)
	}
	// A long report legitimately reads most tickets, so it comes after the count.
	var reporting samples
	supervisor := env.Login("supervisor.jkt")
	for range 5 {
		sent := time.Now()
		supervisor.Get("/api/v1/reports/queues?from=" + harness.Start.AddDate(0, 0, -89).Format(time.DateOnly) + "&to=" + env.Today()).OK(t)
		reporting.add(time.Since(sent))
	}
	reporting.report(t, "report of 90,000 tickets", reportGoal)
	if gaps := harness.Value[int](env, `SELECT (max(queue_sequence) - count(*))::int + (count(*) - count(DISTINCT queue_sequence))::int FROM queue_tickets WHERE service_date = $1::date`, env.Today()); gaps != 0 {
		t.Errorf("queue numbers have %d gaps or duplicates", gaps)
	}
	if twice := harness.Value[int](env, `SELECT count(*)::int FROM (SELECT ticket_id FROM queue_calls GROUP BY ticket_id HAVING count(*) > 1) AS repeated`); twice != 0 {
		t.Errorf("%d tickets were claimed twice", twice)
	}
}
