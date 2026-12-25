package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	audittransport "github.com/safrizalaji16/antrein/backend/internal/audit/transport"
	authtransport "github.com/safrizalaji16/antrein/backend/internal/auth/transport"
	counterstransport "github.com/safrizalaji16/antrein/backend/internal/counters/transport"
	locationstransport "github.com/safrizalaji16/antrein/backend/internal/locations/transport"
	notificationstransport "github.com/safrizalaji16/antrein/backend/internal/notifications/transport"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/config"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	"github.com/safrizalaji16/antrein/backend/internal/platform/logging"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/process"
	queuestransport "github.com/safrizalaji16/antrein/backend/internal/queues/transport"
	realtimeapp "github.com/safrizalaji16/antrein/backend/internal/realtime/app"
	realtimetransport "github.com/safrizalaji16/antrein/backend/internal/realtime/transport"
	reportstransport "github.com/safrizalaji16/antrein/backend/internal/reports/transport"
	schedulestransport "github.com/safrizalaji16/antrein/backend/internal/schedules/transport"
	servicestransport "github.com/safrizalaji16/antrein/backend/internal/services/transport"
	userstransport "github.com/safrizalaji16/antrein/backend/internal/users/transport"
	"github.com/safrizalaji16/antrein/backend/migrations"
)

const (
	scrapeTimeout = 5 * time.Second
	readyTimeout  = 2 * time.Second

	deadlineInterval = 5 * time.Second
	refreshInterval  = 15 * time.Second
	intentInterval   = 30 * time.Second
)

// Open loads configuration and wires the modules for one process.
func Open(ctx context.Context, service string, getenv func(string) string, output io.Writer) (*Modules, error) {
	cfg, err := config.Load(getenv)
	if err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}
	database, err := db.Open(ctx, cfg.DatabaseURL, cfg.DatabaseMaxConns, cfg.StatementTimeout)
	if err != nil {
		return nil, err
	}
	return New(cfg, database, logging.New(output, service, cfg.Environment, cfg.LogLevel, cfg.LogFormat), clock.System)
}

// Router registers every public and internal route.
func (m *Modules) Router(hub *realtimeapp.Hub) *httpserver.Router {
	router := httpserver.NewRouter(m.Logger, m.Metrics, m.Config.PublicURL, m.Config.TrustedProxies)
	m.probes(router)
	session := authtransport.Handler{Service: m.Auth, Origin: m.Config.PublicURL.String(), MaxAge: m.Config.SessionTTL}
	session.Register(router)
	locationstransport.Handler{Service: m.Locations}.Register(router, session.Internal)
	servicestransport.Handler{Service: m.Services}.Register(router, session.Holding)
	schedulestransport.Handler{Service: m.Schedules}.Register(router, session.Holding)
	counterstransport.Handler{Service: m.Counters}.Register(router, session.Holding)
	userstransport.Handler{Service: m.Users}.Register(router, session.Internal)
	queuestransport.Handler{Service: m.Queues}.Register(router, session.Internal)
	notificationstransport.Handler{Service: m.Notifications}.Register(router)
	realtimetransport.Handler{Hub: hub, Queues: m.Queues, Auth: m.Auth, Metrics: m.Metrics, Heartbeat: m.Config.Heartbeat}.Register(router, session.Internal)
	reportstransport.Handler{Service: m.Reports}.Register(router, session.Internal)
	audittransport.Handler{Service: m.Audit}.Register(router, session.Internal)
	return router
}

// NewHub creates this process's stream hub.
func (m *Modules) NewHub() *realtimeapp.Hub {
	hub := realtimeapp.NewHub(m.Realtime, m.Logger, m.Metrics, m.Now, m.Config.RealtimePoll, m.Config.MaxStreams)
	m.Metrics.Collect(func(registry *metrics.Registry) { registry.Set("antrein_streams_active", float64(hub.Active())) })
	return hub
}

func (m *Modules) probes(router *httpserver.Router) {
	router.Handle("GET /healthz", func(w http.ResponseWriter, _ *http.Request) error {
		return httpserver.Data(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Handle("GET /readyz", func(w http.ResponseWriter, r *http.Request) error {
		if err := m.Ready(r.Context()); err != nil {
			m.Logger.WarnContext(r.Context(), "not ready", "error", err)
			return &fault.Error{Kind: fault.KindUnavailable, Code: "NOT_READY", Message: "Layanan belum siap."}
		}
		return httpserver.Data(w, http.StatusOK, map[string]string{"status": "ready"})
	})
}

// Ready verifies the database and that its schema fits this binary. A newer
// schema is accepted because migrations are backward compatible for one release.
func (m *Modules) Ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()
	var version int
	var dirty bool
	if err := m.DB.Pool.QueryRow(ctx, `SELECT version, dirty FROM schema_migrations`).Scan(&version, &dirty); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if dirty || version < migrations.Version {
		return fmt.Errorf("schema version %d (dirty: %t) does not satisfy %d", version, dirty, migrations.Version)
	}
	return nil
}

// private serves metrics and probes away from the public listener.
func (m *Modules) private(ctx context.Context) error {
	if m.Config.MetricsAddr == "" {
		<-ctx.Done()
		return nil
	}
	router := httpserver.NewRouter(m.Logger, m.Metrics, m.Config.PublicURL, nil)
	m.probes(router)
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", m.Metrics.Handler())
	mux.Handle("/", router)
	return httpserver.Serve(ctx, httpserver.NewServer(m.Config.MetricsAddr, mux), time.Second, nil)
}

// RunAPI serves HTTP until ctx ends.
func (m *Modules) RunAPI(ctx context.Context) error {
	defer m.DB.Pool.Close()
	hub := m.NewHub()
	router := m.Router(hub)
	m.Logger.InfoContext(ctx, "api started", "address", m.Config.HTTPAddr)
	err := process.Group(ctx,
		func(ctx context.Context) error {
			return httpserver.Serve(ctx, httpserver.NewServer(m.Config.HTTPAddr, router), m.Config.ShutdownGrace, hub.Drain)
		},
		m.private,
		func(ctx context.Context) error { hub.Run(ctx); return nil })
	m.Logger.Info("api stopped")
	return err
}

// RunWorker runs the background jobs until ctx ends. PostgreSQL decides what is
// due, so a restart or a second worker neither loses nor repeats work.
func (m *Modules) RunWorker(ctx context.Context) error {
	defer m.DB.Pool.Close()
	m.Logger.InfoContext(ctx, "worker started")
	counted := func(work func(context.Context) (int, error)) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := work(ctx)
			return err
		}
	}
	err := process.Group(ctx, m.private,
		m.every("outbox", m.Config.WorkerInterval, counted(m.Dispatcher.Run)),
		m.every("deadlines", deadlineInterval, counted(m.Queues.CloseDeadlines)),
		m.every("restores", deadlineInterval, counted(m.Queues.CloseRestores)),
		m.every("promises", refreshInterval, counted(m.Queues.RefreshPromises)),
		m.every("browser_alerts", intentInterval, counted(m.Notifications.ExpireIntents)),
		m.every("retention", m.Config.RetentionInterval, m.Retention.Run))
	m.Logger.Info("worker stopped")
	return err
}

// every repeats one job. A failing job is logged when its state changes, not on
// every tick, and never stops the other jobs.
func (m *Modules) every(name string, interval time.Duration, work func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		healthy := true
		for {
			err := work(ctx)
			switch {
			case ctx.Err() != nil:
				return nil
			case err != nil:
				m.Metrics.Inc("antrein_worker_runs_total", "job", name, "outcome", "failed")
				if healthy {
					m.Logger.ErrorContext(ctx, "job failing", "job", name, "error", err)
				}
			default:
				m.Metrics.Inc("antrein_worker_runs_total", "job", name, "outcome", "succeeded")
				m.Metrics.Set("antrein_worker_last_success_timestamp", float64(m.Now().Unix()), "job", name)
				if !healthy {
					m.Logger.InfoContext(ctx, "job recovered", "job", name)
				}
			}
			healthy = err == nil || errors.Is(err, context.Canceled)
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}
	}
}
