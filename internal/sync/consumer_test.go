//go:build integration

package sync

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestHandleMessageValidEvent(t *testing.T) {
	ctx := context.Background()
	ch, err := NewCHWriter(ctx, "clickhouse://localhost:9000/default", 1, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	cache := NewCache(redis.NewClient(&redis.Options{Addr: "localhost:6379"}), time.Hour)
	raw := []byte(`{"type":"user.created","user_id":77,"country":"AU","app_version":"4.2","products":["iview"],"device_tokens":["z"]}`)
	if err := HandleMessage(ctx, raw, ch, cache); err != nil {
		t.Fatalf("valid event should not error: %v", err)
	}
}

func TestHandleMessageBadPayload(t *testing.T) {
	ctx := context.Background()
	ch, _ := NewCHWriter(ctx, "clickhouse://localhost:9000/default", 1, time.Hour)
	cache := NewCache(redis.NewClient(&redis.Options{Addr: "localhost:6379"}), time.Hour)
	if err := HandleMessage(ctx, []byte("not json"), ch, cache); err == nil {
		t.Fatal("bad payload should return error for DLQ routing")
	}
}
