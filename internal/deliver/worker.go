package deliver

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/egress"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
)

type Worker struct {
	Sender     Sender
	Shaper     *egress.Shaper // nil in unit tests
	Emit       func(context.Context, messages.NotificationEvent) error
	DLQ        func(context.Context, []byte) error
	Prune      func(context.Context, messages.ChannelMessage) // optional
	MaxRetries int
}

// Handle processes one raw channel message: emit sent, shape, send with
// bounded retry, then emit delivered / failed and route to DLQ as needed.
// It always returns nil for a processed message (effects handled internally)
// so the caller may commit the offset; it returns ctx.Err() only on cancel.
func (w *Worker) Handle(ctx context.Context, raw []byte) error {
	m, err := messages.UnmarshalChannel(raw)
	if err != nil {
		obs.Logger().Error("bad channel message", "err", err)
		return w.DLQ(ctx, raw)
	}
	if err := w.Emit(ctx, m.Event(messages.EventSent, "")); err != nil {
		return err
	}
	if w.Shaper != nil {
		if err := w.Shaper.Wait(ctx); err != nil {
			return err
		}
	}
	for attempt := 0; attempt <= w.MaxRetries; attempt++ {
		err := w.Sender.Send(ctx, m)
		if err == nil {
			return w.Emit(ctx, m.Event(messages.EventDelivered, ""))
		}
		if p, ok := AsPermanent(err); ok {
			if w.Prune != nil {
				w.Prune(ctx, m)
			}
			return w.Emit(ctx, m.Event(messages.EventFailed, p.Reason))
		}
		obs.Logger().Warn("delivery attempt failed", "nid", m.NID(), "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 50 * time.Millisecond):
		}
	}
	if err := w.DLQ(ctx, raw); err != nil {
		return err
	}
	return w.Emit(ctx, m.Event(messages.EventFailed, "exhausted"))
}

// Run consumes a channel topic until ctx is cancelled.
func (w *Worker) Run(ctx context.Context, reader *kafka.Reader) error {
	defer reader.Close()
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		if err := w.Handle(ctx, msg.Value); err != nil {
			return err
		}
		if err := reader.CommitMessages(ctx, msg); err != nil {
			return err
		}
	}
}
