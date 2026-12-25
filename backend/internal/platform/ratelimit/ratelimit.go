// Package ratelimit bounds abuse-sensitive operations inside one API replica.
// ADR-0004 allows a single active API process while Redis is disabled, so an
// in-process limiter observes all traffic. It never owns queue correctness.
package ratelimit

import (
	"sync"
	"time"
)

// Rule allows Limit events per Window for one key.
type Rule struct {
	Limit  int
	Window time.Duration
}

type bucket struct {
	tokens  float64
	updated time.Time
	window  time.Duration
}

// Limiter is a token-bucket limiter with bounded memory.
type Limiter struct {
	mu      sync.Mutex
	now     func() time.Time
	buckets map[string]*bucket
	max     int
}

func New(now func() time.Time) *Limiter {
	return &Limiter{now: now, buckets: make(map[string]*bucket), max: 100_000}
}

// Allow consumes one event and reports how long to wait when it is refused.
func (l *Limiter) Allow(key string, rule Rule) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	rate := float64(rule.Limit) / rule.Window.Seconds()
	current, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= l.max {
			l.evict(now)
		}
		current = &bucket{tokens: float64(rule.Limit), updated: now, window: rule.Window}
		l.buckets[key] = current
	}
	if elapsed := now.Sub(current.updated).Seconds(); elapsed > 0 {
		current.tokens = min(float64(rule.Limit), current.tokens+elapsed*rate)
		current.updated = now
	}
	if current.tokens >= 1 {
		current.tokens--
		return true, 0
	}
	return false, time.Duration((1 - current.tokens) / rate * float64(time.Second))
}

// evict drops refilled buckets; if none are idle it resets the table so memory
// stays bounded even under a distributed key flood.
func (l *Limiter) evict(now time.Time) {
	for key, item := range l.buckets {
		if now.Sub(item.updated) >= item.window {
			delete(l.buckets, key)
		}
	}
	if len(l.buckets) >= l.max {
		clear(l.buckets)
	}
}
