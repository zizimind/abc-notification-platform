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
	if shutdown, err := obs.Init(ctx, "mobile-worker", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	evWriter := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notification.events", AllowAutoTopicCreation: true}
	dlq := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notif.mobile.dlq", AllowAutoTopicCreation: true}
	w := &deliver.Worker{
		Sender: deliver.NewSim("mobile", 0.02),
		Shaper: egress.NewShaper(ratelimit.NewLimiter(rdb), "mobile", cfg.QPS("mobile")),
		Emit: func(c context.Context, e messages.NotificationEvent) error {
			b, _ := e.Marshal()
			return evWriter.WriteMessages(c, kafka.Message{Key: []byte(e.NID), Value: b})
		},
		DLQ:        func(c context.Context, b []byte) error { return dlq.WriteMessages(c, kafka.Message{Value: b}) },
		MaxRetries: 3,
	}
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: cfg.KafkaBrokers, Topic: "notif.mobile", GroupID: "mobile-worker"})
	obs.Logger().Info("mobile-worker started")
	if err := w.Run(ctx, reader); err != nil {
		obs.Logger().Error("mobile-worker stopped", "err", err)
	}
}
