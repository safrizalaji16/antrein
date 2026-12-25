// Package bootstrap is the composition root: the only place that wires module
// repositories, application services, and transports together.
package bootstrap

import (
	"context"
	"log/slog"
	_ "time/tzdata" // Location time zones must resolve in images without zoneinfo.

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	auditrepository "github.com/safrizalaji16/antrein/backend/internal/audit/repository"
	authapp "github.com/safrizalaji16/antrein/backend/internal/auth/app"
	authrepository "github.com/safrizalaji16/antrein/backend/internal/auth/repository"
	countersapp "github.com/safrizalaji16/antrein/backend/internal/counters/app"
	countersrepository "github.com/safrizalaji16/antrein/backend/internal/counters/repository"
	locationsapp "github.com/safrizalaji16/antrein/backend/internal/locations/app"
	locationsrepository "github.com/safrizalaji16/antrein/backend/internal/locations/repository"
	notificationsapp "github.com/safrizalaji16/antrein/backend/internal/notifications/app"
	notificationsrepository "github.com/safrizalaji16/antrein/backend/internal/notifications/repository"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/config"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/idempotency"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ratelimit"
	"github.com/safrizalaji16/antrein/backend/internal/platform/secure"
	queuesapp "github.com/safrizalaji16/antrein/backend/internal/queues/app"
	queuesrepository "github.com/safrizalaji16/antrein/backend/internal/queues/repository"
	realtimeapp "github.com/safrizalaji16/antrein/backend/internal/realtime/app"
	realtimerepository "github.com/safrizalaji16/antrein/backend/internal/realtime/repository"
	reportsapp "github.com/safrizalaji16/antrein/backend/internal/reports/app"
	reportsrepository "github.com/safrizalaji16/antrein/backend/internal/reports/repository"
	retentionapp "github.com/safrizalaji16/antrein/backend/internal/retention/app"
	retentionrepository "github.com/safrizalaji16/antrein/backend/internal/retention/repository"
	schedulesapp "github.com/safrizalaji16/antrein/backend/internal/schedules/app"
	schedulesrepository "github.com/safrizalaji16/antrein/backend/internal/schedules/repository"
	servicesapp "github.com/safrizalaji16/antrein/backend/internal/services/app"
	servicesrepository "github.com/safrizalaji16/antrein/backend/internal/services/repository"
	usersapp "github.com/safrizalaji16/antrein/backend/internal/users/app"
	usersrepository "github.com/safrizalaji16/antrein/backend/internal/users/repository"
)

// Modules holds every application service of one process.
type Modules struct {
	Config   config.Config
	DB       *db.DB
	Logger   *slog.Logger
	Metrics  *metrics.Registry
	Now      clock.Clock
	Realtime realtimerepository.Postgres

	Audit         *auditapp.Service
	Auth          *authapp.Service
	Users         *usersapp.Service
	Locations     *locationsapp.Service
	Services      *servicesapp.Service
	Schedules     *schedulesapp.Service
	Counters      *countersapp.Service
	Queues        *queuesapp.Service
	Notifications *notificationsapp.Service
	Reports       *reportsapp.Service
	Retention     *retentionapp.Service
	Dispatcher    *realtimeapp.Dispatcher
}

// New wires the modules around an open database. now is injectable for tests.
func New(cfg config.Config, database *db.DB, logger *slog.Logger, now clock.Clock) (*Modules, error) {
	cipher, err := secure.NewCipher(cfg.Keys.FieldCipher)
	if err != nil {
		return nil, err
	}
	digests := make([]*secure.Digest, 0, 6)
	for _, key := range [][]byte{cfg.Keys.SessionPepper, cfg.Keys.CSRF, cfg.Keys.PIIDigest, cfg.Keys.PublicToken, cfg.Keys.CheckInQR, cfg.Keys.Ledger} {
		digest, err := secure.NewDigest(key)
		if err != nil {
			return nil, err
		}
		digests = append(digests, digest)
	}
	pepper, csrf, pii, tokens, qr, ledger := digests[0], digests[1], digests[2], digests[3], digests[4], digests[5]

	registry := metrics.New()
	var limiter *ratelimit.Limiter
	if cfg.RateLimitEnabled {
		limiter = ratelimit.New(now)
	}
	events := &outbox.Writer{DB: database, Now: now}
	locationsRepo := locationsrepository.Postgres{DB: database}
	servicesRepo := servicesrepository.Postgres{DB: database}
	schedulesRepo := schedulesrepository.Postgres{DB: database}
	countersRepo := countersrepository.Postgres{DB: database}
	queuesRepo := queuesrepository.Postgres{DB: database}

	m := &Modules{Config: cfg, DB: database, Logger: logger, Metrics: registry, Now: now, Realtime: realtimerepository.Postgres{DB: database}}
	m.Audit = &auditapp.Service{Repo: auditrepository.Postgres{DB: database}, Metrics: registry, Now: now}
	m.Auth = &authapp.Service{Repo: authrepository.Postgres{DB: database}, Tx: database, Audit: m.Audit, Pepper: pepper, CSRF: csrf, Limiter: limiter, Metrics: registry, Now: now,
		Lifetimes: authapp.Lifetimes{Access: cfg.AccessTTL, RefreshIdle: cfg.RefreshIdleTTL, Absolute: cfg.SessionTTL}}
	m.Users = &usersapp.Service{Repo: usersrepository.Postgres{DB: database}, Tx: database, Audit: m.Audit, Sessions: m.Auth, Now: now}
	m.Locations = &locationsapp.Service{Repo: locationsRepo, Tx: database, Audit: m.Audit, Outbox: events, Now: now}
	m.Schedules = &schedulesapp.Service{Repo: schedulesRepo, Services: servicesRepo, Locations: locationsRepo, Tx: database, Audit: m.Audit, Outbox: events, Now: now}
	m.Services = &servicesapp.Service{Repo: servicesRepo, Locations: locationsRepo, Guard: m.Schedules, Tx: database, Audit: m.Audit, Outbox: events, Now: now}
	m.Counters = &countersapp.Service{Repo: countersRepo, Locations: locationsRepo, Tx: database, Audit: m.Audit, Outbox: events, Now: now}
	m.Notifications = &notificationsapp.Service{Repo: notificationsrepository.Postgres{DB: database}, Queue: queuesRepo, Tx: database, Outbox: events, Metrics: registry, Now: now}
	m.Queues = &queuesapp.Service{Repo: queuesRepo, Locations: locationsRepo, Services: servicesRepo, Schedules: schedulesRepo, Counters: countersRepo, Alerts: m.Notifications, Tx: database,
		Idempotency: &idempotency.Store{DB: database, Cipher: cipher, Digest: tokens, Now: now},
		Audit:       m.Audit, Outbox: events, Cipher: cipher, PII: pii, Tokens: tokens, QR: qr, Limiter: limiter, Metrics: registry, Now: now}
	m.Notifications.Tickets = m.Queues
	m.Reports = &reportsapp.Service{Repo: reportsrepository.Postgres{DB: database}, Audit: m.Audit}
	m.Retention = &retentionapp.Service{Repo: retentionrepository.Postgres{DB: database}, Tx: database, Ledger: ledger, Metrics: registry, Logger: logger, Now: now}
	m.Dispatcher = &realtimeapp.Dispatcher{Repo: m.Realtime, Tx: database, Consumers: []realtimeapp.Consumer{m.Notifications}, Metrics: registry, Now: now}
	registry.Collect(func(*metrics.Registry) { m.gauges(queuesRepo) })
	return m, nil
}

// gauges refreshes database-backed gauges on each scrape. A failed scrape only
// flips one gauge, so monitoring cannot take the process down.
func (m *Modules) gauges(queue queuesrepository.Postgres) {
	ctx, cancel := context.WithTimeout(context.Background(), scrapeTimeout)
	defer cancel()
	healthy := 1.0
	if active, unsettled, sessions, err := queue.Gauges(ctx, m.Now()); err == nil {
		for status, count := range active {
			m.Metrics.Set("antrein_queue_active_tickets", float64(count), "status", status)
		}
		m.Metrics.Set("antrein_queue_unsettled_tickets", float64(unsettled))
		m.Metrics.Set("antrein_counter_sessions_active", float64(sessions))
	} else {
		healthy = 0
	}
	if pending, oldest, dead, err := m.Realtime.Lag(ctx, m.Now()); err == nil {
		m.Metrics.Set("antrein_outbox_pending", float64(pending))
		m.Metrics.Set("antrein_outbox_oldest_seconds", oldest.Seconds())
		m.Metrics.Set("antrein_outbox_dead_letters", float64(dead))
	} else {
		healthy = 0
	}
	pool := m.DB.Pool.Stat()
	m.Metrics.Set("antrein_db_connections", float64(pool.AcquiredConns()), "state", "in_use")
	m.Metrics.Set("antrein_db_connections", float64(pool.IdleConns()), "state", "idle")
	m.Metrics.Set("antrein_db_up", healthy)
}
