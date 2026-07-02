package sync

import (
	"context"

	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/events"
	"github.com/zeeshan/abc-notify/internal/obs"
)

func HandleMessage(ctx context.Context, raw []byte, ch *CHWriter, cache *Cache) error {
	e, err := events.Unmarshal(raw)
	if err != nil {
		return err
	}
	ch.Add(e)
	return cache.Write(ctx, e)
}

func Run(ctx context.Context, brokers []string, ch *CHWriter, cache *Cache, dlq *kafka.Writer) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers, Topic: "user.events", GroupID: "sync-worker",
	})
	defer r.Close()
	for {
		m, err := r.FetchMessage(ctx)
		if err != nil {
			return
		}
		if err := HandleMessage(ctx, m.Value, ch, cache); err != nil {
			obs.Logger().Error("dlq", "err", err)
			_ = dlq.WriteMessages(ctx, kafka.Message{Value: m.Value})
		}
		_ = r.CommitMessages(ctx, m) // offset committed after sink/DLQ
	}
}
