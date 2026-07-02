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
	if shutdown, err := obs.Init(ctx, "email-worker", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	evWriter := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notification.events", AllowAutoTopicCreation: true}
	dlq := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notif.email.dlq", AllowAutoTopicCreation: true}
	w := &deliver.Worker{
		Sender: deliver.NewEmail(cfg.SMTPAddr, cfg.MailFrom, cfg.EventsBaseURL),
		Shaper: egress.NewShaper(ratelimit.NewLimiter(rdb), "email", cfg.QPS("email")),
		Emit: func(c context.Context, e messages.NotificationEvent) error {
			b, _ := e.Marshal()
			return evWriter.WriteMessages(c, kafka.Message{Key: []byte(e.NID), Value: b})
		},
		DLQ:        func(c context.Context, b []byte) error { return dlq.WriteMessages(c, kafka.Message{Value: b}) },
		MaxRetries: 3,
	}
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: cfg.KafkaBrokers, Topic: "notif.email", GroupID: "email-worker"})
	obs.Logger().Info("email-worker started")
	if err := w.Run(ctx, reader); err != nil {
		obs.Logger().Error("email-worker stopped", "err", err)
	}
}
