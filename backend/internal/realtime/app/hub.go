package app

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	realtime "github.com/safrizalaji16/antrein/backend/internal/realtime/domain"
)

// Hub fans persisted hints to the streams of this process. It holds no queue
// state: losing it costs clients one REST refetch.
type Hub struct {
	Repo    realtime.Repository
	Logger  *slog.Logger
	Metrics *metrics.Registry
	Now     clock.Clock
	Poll    time.Duration
	Max     int

	mu        sync.Mutex
	scopes    map[string]map[*Subscription]struct{}
	groups    map[string]int
	total     int
	draining  chan struct{}
	drained   bool
	suspended bool
}

// Subscription is one live stream. Hints is closed when the hub drops it.
type Subscription struct {
	Hints chan realtime.Hint
	scope string
	group string
}

func NewHub(repo realtime.Repository, logger *slog.Logger, registry *metrics.Registry, now clock.Clock, poll time.Duration, maximum int) *Hub {
	return &Hub{Repo: repo, Logger: logger, Metrics: registry, Now: now, Poll: poll, Max: maximum,
		scopes: map[string]map[*Subscription]struct{}{}, groups: map[string]int{}, draining: make(chan struct{})}
}

var (
	errStreamLimit = &fault.Error{Kind: fault.KindRateLimited, Code: "STREAM_LIMIT_REACHED", Message: "Terlalu banyak halaman terbuka. Pembaruan tetap berjalan berkala.", RetryAfter: 15 * time.Second}
	errSuspended   = &fault.Error{Kind: fault.KindUnavailable, Code: "REALTIME_UNAVAILABLE", Message: "Pembaruan langsung sedang terganggu. Pembaruan tetap berjalan berkala.", RetryAfter: 5 * time.Second}
	errProcessFull = &fault.Error{Kind: fault.KindUnavailable, Code: "REALTIME_UNAVAILABLE", Message: "Pembaruan langsung sedang penuh. Pembaruan tetap berjalan berkala.", RetryAfter: 15 * time.Second}
)

// Subscribe registers a stream. group and limit cap concurrent streams of one
// capability, session, or display.
func (h *Hub) Subscribe(scope, group string, limit int) (*Subscription, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.suspended {
		h.Metrics.Inc("antrein_stream_rejections_total", "reason", "suspended")
		return nil, errSuspended
	}
	if h.drained || h.total >= h.Max {
		h.Metrics.Inc("antrein_stream_rejections_total", "reason", "process")
		return nil, errProcessFull
	}
	if h.groups[group] >= limit {
		h.Metrics.Inc("antrein_stream_rejections_total", "reason", "scope")
		return nil, errStreamLimit
	}
	subscription := &Subscription{Hints: make(chan realtime.Hint, realtime.QueueDepth), scope: scope, group: group}
	if h.scopes[scope] == nil {
		h.scopes[scope] = map[*Subscription]struct{}{}
	}
	h.scopes[scope][subscription] = struct{}{}
	h.groups[group]++
	h.total++
	return subscription, nil
}

// Unsubscribe is safe to call after the hub already dropped the stream.
func (h *Hub) Unsubscribe(subscription *Subscription) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.remove(subscription)
}

func (h *Hub) remove(subscription *Subscription) {
	if _, ok := h.scopes[subscription.scope][subscription]; !ok {
		return
	}
	delete(h.scopes[subscription.scope], subscription)
	if len(h.scopes[subscription.scope]) == 0 {
		delete(h.scopes, subscription.scope)
	}
	if h.groups[subscription.group]--; h.groups[subscription.group] <= 0 {
		delete(h.groups, subscription.group)
	}
	h.total--
	close(subscription.Hints)
}

// Active returns the number of live streams.
func (h *Hub) Active() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.total
}

// Suspended reports whether hints currently arrive too late to be useful.
func (h *Hub) Suspended() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.suspended
}

// suspend ends every stream while hints are late or unreadable. An open stream
// tells a client that silence means nothing changed; ending it makes the client
// poll PostgreSQL-backed REST until streams are accepted again.
func (h *Hub) suspend(ctx context.Context, suspended bool, cause error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.suspended == suspended {
		return
	}
	h.suspended = suspended
	if !suspended {
		h.Logger.InfoContext(ctx, "realtime hints recovered; streams are accepted again")
		return
	}
	h.Logger.ErrorContext(ctx, "realtime hints are late; clients fall back to polling", "streams", h.total, "error", cause)
	for _, subscriptions := range h.scopes {
		for subscription := range subscriptions {
			h.remove(subscription)
		}
	}
}

// Draining is closed when the process starts shutting down.
func (h *Hub) Draining() <-chan struct{} { return h.draining }

// Drain asks every stream to reconnect elsewhere and refuses new ones.
func (h *Hub) Drain() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.drained {
		h.drained = true
		close(h.draining)
	}
}

func (h *Hub) publish(hint realtime.Hint) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for subscription := range h.scopes[hint.Scope] {
		select {
		case subscription.Hints <- hint:
		default:
			// A slow client reconciles over REST instead of blocking others.
			h.Metrics.Inc("antrein_stream_slow_clients_total")
			h.remove(subscription)
		}
	}
}

// Run tails durable history until ctx ends. It keeps retrying through database
// outages: clients poll REST meanwhile.
func (h *Hub) Run(ctx context.Context) {
	ticker := time.NewTicker(h.Poll)
	defer ticker.Stop()
	watermark, ready := int64(0), false
	readable := h.Now()
	for {
		err := func() error {
			if !ready {
				current, err := h.Repo.Watermark(ctx)
				if err != nil {
					return err
				}
				watermark, ready = current, true
			}
			for {
				hints, err := h.Repo.After(ctx, watermark, 500)
				if err != nil {
					return err
				}
				for _, hint := range hints {
					watermark = hint.Seq
					h.Metrics.Observe("antrein_realtime_lag_seconds", h.Now().Sub(hint.OccurredAt))
					h.publish(hint)
				}
				if len(hints) < 500 {
					return nil
				}
			}
		}()
		if ctx.Err() != nil {
			return
		}
		stalled, now := false, h.Now()
		if err == nil {
			stalled, err = h.Repo.Stalled(ctx, now.Add(-realtime.StallAfter))
		}
		if err == nil {
			readable = now
		} else {
			stalled = now.Sub(readable) > realtime.StallAfter
		}
		h.suspend(ctx, stalled, err)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Backlog returns hints missed since a cursor, or false when the client must
// reconcile from REST instead.
func (h *Hub) Backlog(ctx context.Context, scope, eventID string) ([]realtime.Hint, bool, error) {
	if eventID == "" {
		return nil, true, nil
	}
	if !ids.Valid(eventID) {
		return nil, false, nil
	}
	seq, found, err := h.Repo.Cursor(ctx, eventID, scope, h.Now().Add(-realtime.ReplayWindow))
	if err != nil || !found {
		return nil, false, err
	}
	until, err := h.Repo.Watermark(ctx)
	if err != nil {
		return nil, false, err
	}
	hints, err := h.Repo.Replay(ctx, scope, seq, until, realtime.ReplayLimit+1)
	if err != nil || len(hints) > realtime.ReplayLimit {
		return nil, false, err
	}
	return hints, true, nil
}
