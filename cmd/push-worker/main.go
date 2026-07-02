package main

import (
	"context"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/deliver"
	"github.com/zeeshan/abc-notify/internal/egress"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
	"github.com/zeeshan/abc-notify/internal/runtimex"
)

func main() {
	ctx, stop := runtimex.SignalContext()
	defer stop()
	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	if shutdown, err := obs.Init(ctx, "push-worker", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	evWriter := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notification.events", AllowAutoTopicCreation: true}
	dlq := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notif.push.dlq", AllowAutoTopicCreation: true}
	w := &deliver.Worker{
		Sender:     deliver.NewWebPush(cfg.VAPIDPublic, cfg.VAPIDPrivate, cfg.VAPIDSubject),
		Shaper:     egress.NewShaper(ratelimit.NewLimiter(rdb), "push", cfg.QPS("push")),
		Emit:       eventEmitter(evWriter),
		DLQ:        func(c context.Context, b []byte) error { return dlq.WriteMessages(c, kafka.Message{Value: b}) },
		MaxRetries: 3,
	}
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: cfg.KafkaBrokers, Topic: "notif.push", GroupID: "push-worker"})
	obs.Logger().Info("push-worker started")
	if err := w.Run(ctx, reader); err != nil {
		obs.Logger().Error("push-worker stopped", "err", err)
	}
}

// eventEmitter marshals a NotificationEvent and produces it keyed by nid.
func eventEmitter(wr *kafka.Writer) func(context.Context, messages.NotificationEvent) error {
	return func(ctx context.Context, e messages.NotificationEvent) error {
		b, err := e.Marshal()
		if err != nil {
			return err
		}
		return wr.WriteMessages(ctx, kafka.Message{Key: []byte(e.NID), Value: b})
	}
}
