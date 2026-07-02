//go:build integration

package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func newTestLimiter(t *testing.T) (*Limiter, context.Context) {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	t.Cleanup(func() { rdb.Close() })
	return NewLimiter(rdb), context.Background()
}

// A full bucket allows a burst up to capacity, then blocks with a positive Retry-After.
func TestAllowBurstThenBlock(t *testing.T) {
	l, ctx := newTestLimiter(t)
	l.rdb.Del(ctx, "rl:burst")
	now := time.Now().UnixMilli()

	for i := range 3 {
		ok, _, err := l.allowAt(ctx, "rl:burst", 3, time.Minute, now)
		if err != nil || !ok {
			t.Fatalf("burst request %d should be allowed: ok=%v err=%v", i, ok, err)
		}
	}
	ok, retry, err := l.allowAt(ctx, "rl:burst", 3, time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("4th request in the same instant should be blocked")
	}
	if retry <= 0 {
		t.Fatalf("expected positive retryAfter, got %v", retry)
	}
}

// After enough time elapses, the bucket refills and a request is allowed again —
// this is the property a fixed-window counter cannot express smoothly.
func TestAllowRefillsOverTime(t *testing.T) {
	l, ctx := newTestLimiter(t)
	l.rdb.Del(ctx, "rl:refill")
	now := time.Now().UnixMilli()

	// Drain the bucket (capacity 3, refills fully over 60s => 1 token / 20s).
	for i := range 3 {
		if ok, _, _ := l.allowAt(ctx, "rl:refill", 3, time.Minute, now); !ok {
			t.Fatalf("drain request %d should be allowed", i)
		}
	}
	if ok, _, _ := l.allowAt(ctx, "rl:refill", 3, time.Minute, now); ok {
		t.Fatal("bucket should be empty immediately after draining")
	}
	// Advance 21s: >= one token (20s) should have refilled.
	later := now + 21_000
	ok, _, err := l.allowAt(ctx, "rl:refill", 3, time.Minute, later)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("a token should have refilled after 21s")
	}
}
