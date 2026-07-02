//go:build integration

package orchestrator

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/messages"
)

type fakeProducer struct {
	mu   sync.Mutex
	msgs []messages.ChannelMessage
}

func (f *fakeProducer) Produce(_ context.Context, _ string, m messages.ChannelMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.msgs = append(f.msgs, m)
	return nil
}

type fakeHydrator struct{ st UserState }

func (h fakeHydrator) Hydrate(_ context.Context, _ int64) (UserState, error) { return h.st, nil }

func TestProcessFansOutAndDedups(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()
	rdb.FlushDB(ctx)

	prod := &fakeProducer{}
	deps := ProcessDeps{
		Hydrator:  fakeHydrator{st: UserState{Channels: []string{"push"}, FreqCap: 5}},
		Producer:  prod,
		Scheduler: NewScheduler(rdb, 4),
		Dedup:     NewRedisDedup(rdb, time.Hour),
		Counter:   NewRedisCounter(rdb, 24*time.Hour),
	}
	batch := messages.NotificationBatch{CampaignID: 9, UserIDs: []int64{1, 1}} // duplicate id
	camp := Campaign{Channels: []string{"push"}, Priority: messages.PriorityNormal, Payload: messages.Payload{Title: "hi"}}

	if err := Process(ctx, batch, camp, deps); err != nil {
		t.Fatal(err)
	}
	if len(prod.msgs) != 1 {
		t.Fatalf("expected 1 fan-out (second is dedup), got %d", len(prod.msgs))
	}
	if prod.msgs[0].Channel != "push" || prod.msgs[0].CampaignID != 9 {
		t.Fatalf("unexpected message: %+v", prod.msgs[0])
	}
}
