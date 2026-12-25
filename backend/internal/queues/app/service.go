// Package app orchestrates queue use cases. Each mutation runs in one
// PostgreSQL transaction that also writes history, audit, and outbox rows.
package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	counters "github.com/safrizalaji16/antrein/backend/internal/counters/domain"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/idempotency"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ratelimit"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
	"github.com/safrizalaji16/antrein/backend/internal/platform/secure"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
	services "github.com/safrizalaji16/antrein/backend/internal/services/domain"
)

// Alert is one customer-facing queue notice.
type Alert struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	OccurredAt time.Time `json:"occurredAt"`
	// BrowserIntentID is set while an opted-in OS notification is undelivered.
	BrowserIntentID *string `json:"browserIntentId"`
}

// AlertReader lists recent notices for the digital ticket.
type AlertReader interface {
	Recent(ctx context.Context, ticketID string) ([]Alert, error)
}

type Service struct {
	Repo        queues.Repository
	Locations   locations.Repository
	Services    services.Repository
	Schedules   schedules.Repository
	Counters    counters.Repository
	Alerts      AlertReader
	Tx          db.Transactor
	Idempotency *idempotency.Store
	Audit       *auditapp.Service
	Outbox      *outbox.Writer
	Cipher      *secure.Cipher
	PII         *secure.Digest
	Tokens      *secure.Digest
	QR          *secure.Digest
	Limiter     *ratelimit.Limiter // nil disables limits in tests
	Metrics     *metrics.Registry
	Now         clock.Clock
}

// Public limits are per ticket or phone where possible. Per-address limits stay
// generous because many customers share one on-site network.
var (
	bookPerPhone   = ratelimit.Rule{Limit: 5, Window: 10 * time.Minute}
	bookPerAddress = ratelimit.Rule{Limit: 60, Window: time.Minute}
	mutatePerToken = ratelimit.Rule{Limit: 15, Window: time.Minute}
	readPerToken   = ratelimit.Rule{Limit: 120, Window: time.Minute}
	missPerAddress = ratelimit.Rule{Limit: 30, Window: time.Minute}
	searchPerUser  = ratelimit.Rule{Limit: 120, Window: time.Minute}
)

func (s *Service) limit(key string, rule ratelimit.Rule) error {
	if s.Limiter == nil {
		return nil
	}
	if ok, wait := s.Limiter.Allow(key, rule); !ok {
		s.Metrics.Inc("antrein_rate_limited_total", "scope", key[:strings.IndexByte(key, ':')])
		return &fault.Error{Kind: fault.KindRateLimited, Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak permintaan. Tunggu sebentar lalu coba lagi.", RetryAfter: wait}
	}
	return nil
}

func nameContext(ticketID string) string   { return "queue_tickets.customer_name:" + ticketID }
func phoneContext(ticketID string) string  { return "queue_tickets.customer_phone:" + ticketID }
func fieldsContext(ticketID string) string { return "queue_tickets.additional_fields:" + ticketID }
func noteContext(ticketID string) string   { return "queue_tickets.internal_note:" + ticketID }

func (s *Service) phoneDigest(phone string) []byte { return s.PII.Sum("phone", phone) }
func (s *Service) nameDigest(term string) []byte   { return s.PII.Sum("name", term) }

func (s *Service) tokenDigest(token string) []byte { return s.Tokens.Sum("public", token) }

// resolve finds the ticket behind a public capability. Unknown, rotated, and
// expired tokens are indistinguishable to the caller.
func (s *Service) resolve(ctx context.Context, token string, rule ratelimit.Rule) (string, error) {
	if len(token) != 43 {
		return "", queues.ErrTicketNotFound
	}
	digest := s.tokenDigest(token)
	if err := s.limit("ticket:"+fmt.Sprintf("%d:%x", rule.Limit, digest[:8]), rule); err != nil {
		return "", err
	}
	id, err := s.Repo.IDByToken(ctx, digest, s.Now())
	if errors.Is(err, queues.ErrTicketNotFound) {
		if limited := s.limit("ticket_miss:"+reqctx.From(ctx).IP, missPerAddress); limited != nil {
			return "", limited
		}
	}
	return id, err
}

// today returns the local date at a location.
func (s *Service) today(location locations.Location) (string, *time.Location, error) {
	zone, err := location.Zone()
	if err != nil {
		return "", nil, fmt.Errorf("load timezone of location %s: %w", location.ID, err)
	}
	return schedules.Today(s.Now(), zone), zone, nil
}

// day resolves one service day from the current configuration.
func (s *Service) day(ctx context.Context, location locations.Location, service services.Service, date string) (schedules.Day, error) {
	zone, err := location.Zone()
	if err != nil {
		return schedules.Day{}, err
	}
	weekly, err := s.Schedules.Weekly(ctx, []string{service.ID})
	if err != nil {
		return schedules.Day{}, err
	}
	exceptions, err := s.Schedules.Exceptions(ctx, location.ID, date, date)
	if err != nil {
		return schedules.Day{}, err
	}
	return schedules.Resolve(date, zone, service.Rules(), weekly[service.ID], exceptions), nil
}

// load ignores counters for other dates: a counter that is open today says
// nothing about tomorrow's wait.
func (s *Service) load(ctx context.Context, serviceID, date, today string) (queues.ServiceLoad, error) {
	loads, err := s.Repo.Loads(ctx, []string{serviceID}, date, s.Now())
	if err != nil {
		return queues.ServiceLoad{}, err
	}
	load := loads[serviceID]
	if date != today {
		load.ActiveCounters = 0
	}
	return load, nil
}

// change describes one committed transition for history, audit, and outbox.
type change struct {
	event    queues.EventType
	publish  outbox.Type
	action   audit.Action
	actor    auditapp.Actor
	reason   string
	previous queues.Status
	before   map[string]any
	after    map[string]any
}

func ticketSnapshot(t *queues.Ticket) map[string]any {
	output := map[string]any{"status": string(t.Status), "call_number": t.TotalCalls, "restore_cycle": t.Cycle, "deadline_at": t.CheckInDeadlineAt.UTC(), "deadline_revision": t.DeadlineRevision, "policy_version": t.Policy.Version}
	if t.CounterID != "" {
		output["counter_id"] = t.CounterID
	}
	return output
}

// record appends history, audit, and outbox rows for a saved ticket.
func (s *Service) record(ctx context.Context, t *queues.Ticket, c change) error {
	now := s.Now()
	if err := s.Repo.AppendEvent(ctx, queues.Event{TicketID: t.ID, Type: c.event, Previous: c.previous, Next: t.Status, ActorType: string(c.actor.Type), ActorID: userID(c.actor),
		Reason: c.reason, CounterID: t.CounterID, At: now}); err != nil {
		return fmt.Errorf("append queue event: %w", err)
	}
	if c.after == nil {
		c.after = ticketSnapshot(t)
	}
	if c.before != nil {
		c.after["previous_status"], c.after["new_status"] = string(c.previous), string(t.Status)
	}
	if err := s.Audit.Record(ctx, auditapp.Entry{Action: c.action, Actor: c.actor, EntityID: t.ID, LocationID: t.LocationID, Reason: c.reason, Before: c.before, After: c.after}); err != nil {
		return err
	}
	return s.Outbox.Append(ctx, outbox.Event{Type: c.publish, TicketID: t.ID, LocationID: t.LocationID, ServiceIDs: []string{t.ServiceID}, ServiceDate: t.ServiceDate})
}

// userID keeps customer pseudonyms out of the internal actor column.
func userID(actor auditapp.Actor) string {
	if actor.Type == audit.ActorUser {
		return actor.ID
	}
	return ""
}

// transition applies a domain operation to a locked ticket and persists it.
func (s *Service) transition(ctx context.Context, t *queues.Ticket, c change, apply func(now time.Time) error) error {
	c.previous, c.before = t.Status, ticketSnapshot(t)
	now := s.Now()
	if err := apply(now); err != nil {
		return err
	}
	if err := s.Repo.Save(ctx, t, c.previous, now); err != nil {
		return err
	}
	if err := s.record(ctx, t, c); err != nil {
		return err
	}
	s.Metrics.Inc("antrein_queue_transitions_total", "event", string(c.event))
	return nil
}
