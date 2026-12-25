// Package app materializes outbox events into browser hints and fans them out
// to local subscribers.
package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	realtime "github.com/safrizalaji16/antrein/backend/internal/realtime/domain"
)

// Consumer reacts to an event inside the dispatch transaction.
type Consumer interface {
	Consume(ctx context.Context, event realtime.Pending) error
}

// Dispatcher is the idempotent outbox consumer run by the worker.
type Dispatcher struct {
	Repo      realtime.Repository
	Tx        db.Transactor
	Consumers []Consumer
	Metrics   *metrics.Registry
	Now       clock.Clock
}

const (
	dispatchBatch = 100
	maxAttempts   = 8
)

// Run drains due events. A failing event is retried alone with backoff and
// becomes a dead letter after bounded attempts, so it cannot block others. It
// continues until nothing is due because consumers may append follow-up events.
func (d *Dispatcher) Run(ctx context.Context) (int, error) {
	total := 0
	for {
		count, failed, err := d.batch(ctx)
		total += count
		if err != nil {
			return total, err
		}
		if failed != nil {
			if err := d.fail(ctx, *failed); err != nil {
				return total, err
			}
			continue
		}
		if count == 0 {
			return total, nil
		}
	}
}

type failure struct {
	event realtime.Pending
	cause error
}

func (d *Dispatcher) batch(ctx context.Context) (int, *failure, error) {
	count := 0
	var failed *failure
	var latency []time.Duration
	err := d.Tx.InTx(ctx, func(ctx context.Context) error {
		count, failed, latency = 0, nil, nil
		events, err := d.Repo.ClaimPending(ctx, d.Now(), dispatchBatch)
		if err != nil {
			return err
		}
		for _, event := range events {
			if err := d.dispatch(ctx, event); err != nil {
				failed = &failure{event: event, cause: err}
				return err
			}
			count++
			latency = append(latency, d.Now().Sub(event.OccurredAt))
		}
		return nil
	})
	if failed != nil {
		return 0, failed, nil
	}
	if err != nil {
		return 0, nil, err
	}
	for _, item := range latency {
		d.Metrics.Observe("antrein_outbox_delivery_seconds", item)
	}
	return count, nil, nil
}

func (d *Dispatcher) dispatch(ctx context.Context, event realtime.Pending) error {
	if event.Malformed != nil {
		return fmt.Errorf("read payload: %w", event.Malformed)
	}
	var dates []string
	if event.ServiceDate == "" && len(event.ServiceIDs) > 0 {
		open, err := d.Repo.OpenDates(ctx, event.ServiceIDs)
		if err != nil {
			return err
		}
		for _, items := range open {
			dates = append(dates, items...)
		}
		slices.Sort(dates)
		dates = slices.Compact(dates)
	}
	now := d.Now()
	for _, route := range realtime.Routes(event, dates) {
		if err := d.Repo.Append(ctx, event.ID, route, event.OccurredAt, now); err != nil {
			return fmt.Errorf("append hint: %w", err)
		}
	}
	for _, consumer := range d.Consumers {
		if err := consumer.Consume(ctx, event); err != nil {
			return err
		}
	}
	return d.Repo.MarkPublished(ctx, event.ID, now)
}

func (d *Dispatcher) fail(ctx context.Context, item failure) error {
	if errors.Is(item.cause, context.Canceled) || errors.Is(item.cause, context.DeadlineExceeded) {
		return item.cause
	}
	now := d.Now()
	attempt := item.event.Attempts + 1
	next := now.Add(min(time.Duration(1<<min(attempt, 10))*time.Second, 5*time.Minute))
	var dead *time.Time
	if attempt >= maxAttempts {
		dead = &now
		d.Metrics.Inc("antrein_outbox_dead_letters_total", "event", item.event.Type)
	}
	d.Metrics.Inc("antrein_outbox_failures_total", "event", item.event.Type)
	reason := item.cause.Error()
	if len(reason) > 300 {
		reason = reason[:300]
	}
	return d.Repo.MarkFailed(ctx, item.event.ID, reason, next, dead)
}
