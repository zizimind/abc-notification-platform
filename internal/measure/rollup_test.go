//go:build integration

package measure

import (
	"context"
	"testing"

	"github.com/ClickHouse/clickhouse-go/v2"
)

func TestRollupWritesEngagement(t *testing.T) {
	ctx := context.Background()
	opts, _ := clickhouse.ParseDSN("clickhouse://localhost:9000/default")
	conn, _ := clickhouse.Open(opts)
	// seed one opened event for a user
	b, _ := conn.PrepareBatch(ctx, "INSERT INTO notification_events (nid, campaign_id, user_id, channel, type)")
	b.Append("1:515151:push", int64(1), int64(515151), "push", "opened")
	b.Send()

	n, err := RollupEngagement(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatalf("expected >=1 row rolled up, got %d", n)
	}
	var eng float64
	conn.QueryRow(ctx, "SELECT max(engagement) FROM users_attr WHERE user_id=515151").Scan(&eng)
	if eng <= 0 {
		t.Fatalf("expected engagement > 0 for active user, got %v", eng)
	}
}
