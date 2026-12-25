// Package transport serves ADR-0004 Server-Sent Events.
package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	authapp "github.com/safrizalaji16/antrein/backend/internal/auth/app"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	queuesapp "github.com/safrizalaji16/antrein/backend/internal/queues/app"
	realtimeapp "github.com/safrizalaji16/antrein/backend/internal/realtime/app"
	realtime "github.com/safrizalaji16/antrein/backend/internal/realtime/domain"
)

const (
	perTicket  = 4
	perSession = 3
	perDisplay = 10

	recheckEvery = 25 * time.Second
	writeTimeout = 10 * time.Second
)

type Handler struct {
	Hub       *realtimeapp.Hub
	Queues    *queuesapp.Service
	Auth      *authapp.Service
	Metrics   *metrics.Registry
	Heartbeat time.Duration
}

func (h Handler) Register(router *httpserver.Router, internal httpserver.Middleware) {
	router.Handle("GET /api/v1/queues/{publicId}/events", h.ticket)
	router.Handle("GET /api/v1/displays/{code}/events", h.display)
	router.Handle("GET /api/v1/staff/realtime", h.staff, internal)
}

func (h Handler) ticket(w http.ResponseWriter, r *http.Request) error {
	id, serviceID, date, err := h.Queues.TicketScope(r.Context(), r.PathValue("publicId"))
	if err != nil {
		return err
	}
	return h.stream(w, r, stream{class: "ticket", scope: realtime.ServiceDayScope(serviceID, date), group: "ticket:" + id, limit: perTicket})
}

func (h Handler) display(w http.ResponseWriter, r *http.Request) error {
	id, err := h.Queues.DisplayScope(r.Context(), r.PathValue("code"))
	if err != nil {
		return err
	}
	return h.stream(w, r, stream{class: "display", scope: realtime.DisplayScope(id), group: "display:" + id, limit: perDisplay})
}

func (h Handler) staff(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.QueryID(r, "locationId")
	if err != nil {
		return err
	}
	if id == "" {
		return fault.InvalidField("locationId", "Pilih lokasi.")
	}
	principal := auth.PrincipalFrom(r.Context())
	if err := principal.Require(auth.QueuesRead, id); err != nil {
		return err
	}
	return h.stream(w, r, stream{class: "staff", scope: realtime.LocationScope(id), group: "session:" + principal.FamilyID, limit: perSession, expires: principal.ExpiresAt,
		recheck: func(ctx context.Context) bool {
			cookie, err := r.Cookie("__Host-antrein-access")
			if err != nil {
				return false
			}
			current, err := h.Auth.Authenticate(ctx, cookie.Value)
			return err == nil && current.Require(auth.QueuesRead, id) == nil
		}})
}

type stream struct {
	class   string
	scope   string
	group   string
	limit   int
	expires time.Time
	recheck func(ctx context.Context) bool
}

// writer frames events and bounds every write.
type writer struct {
	http.ResponseWriter
	control *http.ResponseController
}

func (w writer) raw(text string) error {
	if err := w.control.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	if _, err := w.Write([]byte(text)); err != nil {
		return err
	}
	return w.control.Flush()
}

func (w writer) hint(hint realtime.Hint) error {
	data, err := json.Marshal(map[string]any{"schemaVersion": 1, "eventId": hint.EventID, "scopeVersion": hint.Version, "occurredAt": hint.OccurredAt.UTC().Format(time.RFC3339Nano)})
	if err != nil {
		return err
	}
	return w.raw(fmt.Sprintf("id: %s\nevent: %s\ndata: %s\n\n", hint.EventID, hint.Event, data))
}

// signal sends an ephemeral event without an ID, so it never becomes a cursor.
func (w writer) signal(event string, version int64) error {
	return w.raw(fmt.Sprintf("event: %s\ndata: {\"schemaVersion\":1,\"scopeVersion\":%d}\n\n", event, version))
}

// cursor accepts the native header or the documented query parameter, which
// must agree when both are present.
func cursor(r *http.Request) (value string, consistent bool) {
	header, query := r.Header.Get("Last-Event-ID"), r.URL.Query().Get("lastEventId")
	if header != "" && query != "" && header != query {
		return "", false
	}
	if header == "" {
		header = query
	}
	return header, len(header) <= 64
}

func (h Handler) stream(w http.ResponseWriter, r *http.Request, s stream) error {
	ctx := r.Context()
	subscription, err := h.Hub.Subscribe(s.scope, s.group, s.limit)
	if err != nil {
		return err
	}
	defer h.Hub.Unsubscribe(subscription)
	last, consistent := cursor(r)
	backlog, complete := []realtime.Hint(nil), false
	if consistent {
		// Subscribing before reading history means no hint can fall in between;
		// a duplicate only causes one extra refetch.
		if backlog, complete, err = h.Hub.Backlog(ctx, s.scope, last); err != nil {
			return err
		}
	}
	version, err := h.Hub.Repo.ScopeVersion(ctx, s.scope)
	if err != nil {
		return err
	}

	header := w.Header()
	header.Set("Content-Type", "text/event-stream; charset=utf-8")
	header.Set("Cache-Control", "no-cache, no-transform")
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	output := writer{ResponseWriter: w, control: http.NewResponseController(w)}
	h.Metrics.Inc("antrein_streams_opened_total", "class", s.class)
	outcome := "disconnected"
	defer func() { h.Metrics.Inc("antrein_streams_closed_total", "class", s.class, "outcome", outcome) }()

	if output.signal("stream.ready", version) != nil {
		return nil
	}
	if !complete {
		h.Metrics.Inc("antrein_stream_reconciliations_total", "class", s.class)
		if output.signal("reconcile.required", version) != nil {
			return nil
		}
	}
	for _, hint := range backlog {
		if output.hint(hint) != nil {
			return nil
		}
	}
	heartbeat := time.NewTicker(h.Heartbeat)
	defer heartbeat.Stop()
	recheck := time.NewTicker(recheckEvery)
	defer recheck.Stop()
	var expiry <-chan time.Time
	if !s.expires.IsZero() {
		timer := time.NewTimer(time.Until(s.expires))
		defer timer.Stop()
		expiry = timer.C
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-h.Hub.Draining():
			outcome = "draining"
			_ = output.signal("server.draining", version)
			return nil
		case <-expiry:
			outcome = "expired"
			return nil
		case hint, open := <-subscription.Hints:
			if !open {
				outcome = "slow"
				if h.Hub.Suspended() {
					outcome = "suspended"
				}
				_ = output.signal("reconcile.required", version)
				return nil
			}
			version = hint.Version
			if output.hint(hint) != nil {
				return nil
			}
		case <-recheck.C:
			if s.recheck != nil && !s.recheck(ctx) {
				outcome = "revoked"
				return nil
			}
		case <-heartbeat.C:
			if output.raw(": heartbeat\n\n") != nil {
				outcome = "heartbeat_failed"
				return nil
			}
		}
	}
}
