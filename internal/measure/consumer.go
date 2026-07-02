package measure

import (
	"context"

	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
)

func HandleEvent(ctx context.Context, raw []byte, ch *CHWriter, st *Status) error {
	e, err := messages.UnmarshalEvent(raw)
	if err != nil {
		return err
	}
	ch.Add(e)
	return st.Record(ctx, e)
}

func Run(ctx context.Context, reader *kafka.Reader, ch *CHWriter, st *Status, dlq *kafka.Writer) {
	defer reader.Close()
	for {
		m, err := reader.FetchMessage(ctx)
		if err != nil {
			return
		}
		if err := HandleEvent(ctx, m.Value, ch, st); err != nil {
			obs.Logger().Error("events dlq", "err", err)
			_ = dlq.WriteMessages(ctx, kafka.Message{Value: m.Value})
		}
		_ = reader.CommitMessages(ctx, m)
	}
}
