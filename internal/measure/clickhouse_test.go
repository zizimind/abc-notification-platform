//go:build integration

package measure

import (
	"context"
	"testing"
	"time"

	"github.com/zeeshan/abc-notify/internal/messages"
)

func TestCHWriterInsertsEvents(t *testing.T) {
	ctx := context.Background()
	w, err := NewCHWriter(ctx, "clickhouse://localhost:9000/default", 2, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	w.Add(messages.NotificationEvent{NID: "1:700001:push", CampaignID: 1, UserID: 700001, Channel: "push", Type: "sent"})
	w.Add(messages.NotificationEvent{NID: "1:700001:push", CampaignID: 1, UserID: 700001, Channel: "push", Type: "delivered"})
	if err := w.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	var n uint64
	if err := w.conn.QueryRow(ctx, "SELECT count() FROM notification_events WHERE user_id=700001").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n < 2 {
		t.Fatalf("expected >=2 rows, got %d", n)
	}
}
