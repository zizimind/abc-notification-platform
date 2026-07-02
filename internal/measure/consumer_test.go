//go:build integration

package measure

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestHandleEventValid(t *testing.T) {
	ctx := context.Background()
	ch, err := NewCHWriter(ctx, "clickhouse://localhost:9000/default", 1, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	st := NewStatus(redis.NewClient(&redis.Options{Addr: "localhost:6379"}), time.Hour)
	raw := []byte(`{"nid":"2:700002:push","campaign_id":2,"user_id":700002,"channel":"push","type":"delivered"}`)
	if err := HandleEvent(ctx, raw, ch, st); err != nil {
		t.Fatalf("valid event should not error: %v", err)
	}
}

func TestHandleEventBad(t *testing.T) {
	ctx := context.Background()
	ch, _ := NewCHWriter(ctx, "clickhouse://localhost:9000/default", 1, time.Hour)
	st := NewStatus(redis.NewClient(&redis.Options{Addr: "localhost:6379"}), time.Hour)
	if err := HandleEvent(ctx, []byte("not json"), ch, st); err == nil {
		t.Fatal("bad payload should error for DLQ")
	}
}
