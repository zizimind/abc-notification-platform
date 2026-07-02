//go:build integration

package measure

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/messages"
)

func TestStatusMonotonic(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()
	nid := "1:88:push"
	rdb.Del(ctx, "notif:status:"+nid)
	s := NewStatus(rdb, time.Hour)

	must := func(typ string) { _ = s.Record(ctx, messages.NotificationEvent{NID: nid, Type: typ}) }
	must(messages.EventSent)
	must(messages.EventDelivered)
	if v, _ := rdb.Get(ctx, "notif:status:"+nid).Result(); v != messages.EventDelivered {
		t.Fatalf("after sent,delivered => %q", v)
	}
	must(messages.EventOpened)
	must(messages.EventDelivered) // regression attempt must NOT lower the stage
	if v, _ := rdb.Get(ctx, "notif:status:"+nid).Result(); v != messages.EventOpened {
		t.Fatalf("stage must not regress from opened, got %q", v)
	}
	if ttl := rdb.TTL(ctx, "notif:status:"+nid).Val(); ttl <= 0 {
		t.Fatalf("expected TTL, got %v", ttl)
	}
}
