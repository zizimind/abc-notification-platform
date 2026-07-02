package measure

import (
	"context"
	"sync"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/zeeshan/abc-notify/internal/messages"
)

type CHWriter struct {
	conn      driver.Conn
	batchSize int
	mu        sync.Mutex
	buf       []messages.NotificationEvent
}

func NewCHWriter(ctx context.Context, dsn string, batchSize int, flush time.Duration) (*CHWriter, error) {
	opts, err := clickhouse.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	conn, err := clickhouse.Open(opts)
	if err != nil {
		return nil, err
	}
	w := &CHWriter{conn: conn, batchSize: batchSize}
	go func() {
		t := time.NewTicker(flush)
		defer t.Stop()
		for range t.C {
			_ = w.Flush(context.Background())
		}
	}()
	return w, nil
}

func (w *CHWriter) Add(e messages.NotificationEvent) {
	w.mu.Lock()
	w.buf = append(w.buf, e)
	full := len(w.buf) >= w.batchSize
	w.mu.Unlock()
	if full {
		_ = w.Flush(context.Background())
	}
}

func (w *CHWriter) Flush(ctx context.Context) error {
	w.mu.Lock()
	batch := w.buf
	w.buf = nil
	w.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	b, err := w.conn.PrepareBatch(ctx, "INSERT INTO notification_events (nid, campaign_id, user_id, channel, type, reason, ts)")
	if err != nil {
		return err
	}
	for _, e := range batch {
		ts := e.TS
		if ts.IsZero() {
			ts = time.Now()
		}
		if err := b.Append(e.NID, e.CampaignID, e.UserID, e.Channel, e.Type, e.Reason, ts); err != nil {
			return err
		}
	}
	return b.Send()
}
