//go:build integration

package egress

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
)

func TestShaperPaces(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	rdb.Del(context.Background(), "egress:test-paces")
	s := NewShaper(ratelimit.NewLimiter(rdb), "test-paces", 10) // 10 tokens/sec
	ctx := context.Background()

	start := time.Now()
	for i := 0; i < 20; i++ { // 10 burst + 10 paced over ~1s
		if err := s.Wait(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed < 800*time.Millisecond {
		t.Fatalf("20 sends at 10 qps should take ~1s, took %v", elapsed)
	}
}

func TestShaperRespectsContext(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	rdb.Del(context.Background(), "egress:test-ctx")
	s := NewShaper(ratelimit.NewLimiter(rdb), "test-ctx", 1)
	ctx, cancel := context.WithCancel(context.Background())
	_ = s.Wait(ctx) // consume the single token
	cancel()
	if err := s.Wait(ctx); err == nil {
		t.Fatal("expected context error when cancelled while blocked")
	}
}
