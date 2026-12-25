package ratelimit

import (
	"strconv"
	"testing"
	"time"
)

func TestLimiterRefillsAndIsolatesKeys(t *testing.T) {
	now := time.Unix(0, 0)
	limiter := New(func() time.Time { return now })
	rule := Rule{Limit: 2, Window: time.Minute}
	for range 2 {
		if ok, _ := limiter.Allow("a", rule); !ok {
			t.Fatal("request inside the limit was refused")
		}
	}
	ok, wait := limiter.Allow("a", rule)
	if ok || wait <= 0 || wait > 30*time.Second {
		t.Fatalf("Allow() = %v, wait %v", ok, wait)
	}
	if ok, _ := limiter.Allow("b", rule); !ok {
		t.Fatal("another key shares the bucket")
	}
	now = now.Add(30 * time.Second)
	if ok, _ := limiter.Allow("a", rule); !ok {
		t.Fatal("bucket did not refill")
	}
}

func TestLimiterMemoryIsBounded(t *testing.T) {
	limiter := New(time.Now)
	limiter.max = 10
	for index := range 100 {
		limiter.Allow(strconv.Itoa(index), Rule{Limit: 1, Window: time.Hour})
	}
	if len(limiter.buckets) > 10 {
		t.Fatalf("limiter holds %d buckets", len(limiter.buckets))
	}
}
