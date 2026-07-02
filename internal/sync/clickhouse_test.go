//go:build integration

package sync

import (
	"context"
	"testing"
	"time"

	"github.com/zeeshan/abc-notify/internal/events"
)

func TestCHWriterFlushesBatch(t *testing.T) {
	ctx := context.Background()
	w, err := NewCHWriter(ctx, "clickhouse://localhost:9000/default", 2, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	w.Add(events.UserEvent{UserID: 900001, Country: "AU", AppVersion: "4.2", Products: []string{"iview"}})
	w.Add(events.UserEvent{UserID: 900002, Country: "NZ", AppVersion: "4.3", Products: []string{"news"}})
	if err := w.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	// verify count via a direct query
	var n uint64
	if err := w.conn.QueryRow(ctx,
		"SELECT count() FROM users_attr WHERE user_id IN (900001,900002)").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n < 2 {
		t.Fatalf("expected >=2 rows, got %d", n)
	}
}
