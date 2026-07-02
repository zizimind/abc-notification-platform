//go:build integration

package sync

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/events"
)

func TestCacheWritesPrefsAndTokens(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()
	c := NewCache(rdb, time.Hour)
	err := c.Write(ctx, events.UserEvent{UserID: 55, Products: []string{"iview"}, DeviceTokens: []string{"tokA"}})
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := rdb.Get(ctx, "user:55:tokens").Result(); v == "" {
		t.Fatal("tokens not cached")
	}
	ttl := rdb.TTL(ctx, "user:55:prefs").Val()
	if ttl <= 0 {
		t.Fatalf("prefs key should have TTL, got %v", ttl)
	}
}
