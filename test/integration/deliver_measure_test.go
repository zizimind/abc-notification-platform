//go:build integration

package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/deliver"
	"github.com/zeeshan/abc-notify/internal/measure"
	"github.com/zeeshan/abc-notify/internal/messages"
)

// Drives one message through deliver -> events -> ClickHouse + Redis status,
// entirely in-process (no external orchestrator), using the simulated sender.
func TestDeliverToFunnel(t *testing.T) {
	ctx := context.Background()
	uid := time.Now().UnixNano() % 1_000_000_000
	m := messages.ChannelMessage{CampaignID: 909090, UserID: uid, Channel: "sms",
		Payload: messages.Payload{Title: "hi", Body: "b"}}

	ch, err := measure.NewCHWriter(ctx, "clickhouse://localhost:9000/default", 1, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	st := measure.NewStatus(redis.NewClient(&redis.Options{Addr: "localhost:6379"}), time.Hour)

	// deliver: emit routes straight into the measure sink
	w := &deliver.Worker{
		Sender: deliver.NewSim("sms", 0),
		Emit: func(c context.Context, e messages.NotificationEvent) error {
			b, _ := e.Marshal()
			return measure.HandleEvent(c, b, ch, st)
		},
		DLQ:        func(context.Context, []byte) error { return nil },
		MaxRetries: 0,
	}
	raw, _ := ch2raw(m)
	if err := w.Handle(ctx, raw); err != nil {
		t.Fatal(err)
	}
	// status should be at least delivered
	got, _ := redis.NewClient(&redis.Options{Addr: "localhost:6379"}).
		Get(ctx, "notif:status:"+m.NID()).Result()
	if got != messages.EventDelivered {
		t.Fatalf("status = %q, want delivered", got)
	}
	// funnel should show the delivered event
	opts, _ := clickhouse.ParseDSN("clickhouse://localhost:9000/default")
	conn, _ := clickhouse.Open(opts)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		var n uint64
		conn.QueryRow(ctx, "SELECT count() FROM notification_events WHERE nid=?", m.NID()).Scan(&n)
		if n >= 2 { // sent + delivered
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatal("events did not reach ClickHouse")
}

func ch2raw(m messages.ChannelMessage) ([]byte, error) {
	return []byte(fmt.Sprintf(
		`{"campaign_id":%d,"user_id":%d,"channel":%q,"payload":{"title":%q,"body":%q}}`,
		m.CampaignID, m.UserID, m.Channel, m.Payload.Title, m.Payload.Body)), nil
}
