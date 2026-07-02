//go:build integration

package dashboard

import (
	"context"
	"testing"

	"github.com/ClickHouse/clickhouse-go/v2"
)

func TestQueryFunnel(t *testing.T) {
	ctx := context.Background()
	opts, _ := clickhouse.ParseDSN("clickhouse://localhost:9000/default")
	conn, err := clickhouse.Open(opts)
	if err != nil {
		t.Fatal(err)
	}
	// seed a known campaign
	const cid = 424242
	b, _ := conn.PrepareBatch(ctx, "INSERT INTO notification_events (nid, campaign_id, user_id, channel, type)")
	b.Append("424242:1:push", int64(cid), int64(1), "push", "sent")
	b.Append("424242:1:push", int64(cid), int64(1), "push", "delivered")
	b.Append("424242:1:push", int64(cid), int64(1), "push", "opened")
	b.Send()

	f, err := Query(ctx, conn, cid)
	if err != nil {
		t.Fatal(err)
	}
	if f.Sent < 1 || f.Delivered < 1 || f.Opened < 1 {
		t.Fatalf("funnel = %+v", f)
	}
}
