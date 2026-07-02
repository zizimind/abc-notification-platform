//go:build integration

package resolver

import (
	"context"
	"sync"
	"testing"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/messages"
)

type fakeSink struct {
	mu      sync.Mutex
	batches []messages.NotificationBatch
}

func (f *fakeSink) Send(_ context.Context, b messages.NotificationBatch) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.batches = append(f.batches, b)
	return nil
}

func TestResolveStreamsBatches(t *testing.T) {
	ctx := context.Background()
	opts, _ := clickhouse.ParseDSN("clickhouse://localhost:9000/default")
	conn, err := clickhouse.Open(opts)
	if err != nil {
		t.Fatal(err)
	}
	// seed a few known iview/AU rows
	_ = conn.Exec(ctx, "INSERT INTO users_attr (user_id, country, app_version, products) VALUES (700001,'AU','4.2',['iview']),(700002,'AU','4.3',['iview'])")

	sink := &fakeSink{}
	c := campaign.Campaign{
		ID: 555, Channels: []string{"push"},
		SegmentJSON: []byte(`{"and":[{"field":"product","op":"has","value":"iview"},{"field":"country","op":"in","value":["AU"]}]}`),
	}
	if err := Resolve(ctx, c, conn, sink); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	var total int
	for _, b := range sink.batches {
		if b.CampaignID != 555 {
			t.Fatalf("batch tagged wrong campaign: %d", b.CampaignID)
		}
		if len(b.UserIDs) > messages.MaxBatchIDs {
			t.Fatalf("batch exceeds max: %d", len(b.UserIDs))
		}
		total += len(b.UserIDs)
	}
	if total < 2 {
		t.Fatalf("expected >=2 resolved ids, got %d", total)
	}
}
