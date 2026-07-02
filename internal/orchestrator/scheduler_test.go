//go:build integration

package orchestrator

import (
	"context"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestSchedulerDefersThenDrainsOnce(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()
	s := NewScheduler(rdb, 8)
	for i := 0; i < 8; i++ {
		s.clearBucket(ctx, i) // test helper resets buckets
	}
	item := DeferredItem{CampaignID: 1, UserID: 12345, Channels: []string{"push"}}
	if err := s.Defer(ctx, item, 100); err != nil {
		t.Fatal(err)
	}
	// not due yet
	due, err := s.DrainDue(ctx, 50)
	if err != nil || len(due) != 0 {
		t.Fatalf("expected nothing due, got %d err=%v", len(due), err)
	}
	// due now
	due, err = s.DrainDue(ctx, 150)
	if err != nil || len(due) != 1 || due[0].UserID != 12345 {
		t.Fatalf("expected 1 due item, got %+v err=%v", due, err)
	}
	// second drain must be empty (claim removed it)
	due, err = s.DrainDue(ctx, 150)
	if err != nil || len(due) != 0 {
		t.Fatalf("double-drain: expected 0, got %d", len(due))
	}
}
