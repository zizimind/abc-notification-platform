package main

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/deliver"
	"github.com/zeeshan/abc-notify/internal/egress"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
	"github.com/zeeshan/abc-notify/internal/runtimex"
	"github.com/zeeshan/abc-notify/internal/sse"
)

func main() {
	ctx, stop := runtimex.SignalContext()
	defer stop()
	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	if shutdown, err := obs.Init(ctx, "live-worker", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	hub := sse.NewHub()
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	evWriter := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notification.events", AllowAutoTopicCreation: true}
	dlq := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notif.live.dlq", AllowAutoTopicCreation: true}
	w := &deliver.Worker{
		Sender: deliver.NewLive(hub),
		Shaper: egress.NewShaper(ratelimit.NewLimiter(rdb), "live", cfg.QPS("live")),
		Emit: func(c context.Context, e messages.NotificationEvent) error {
			b, _ := e.Marshal()
			return evWriter.WriteMessages(c, kafka.Message{Key: []byte(e.NID), Value: b})
		},
		DLQ:        func(c context.Context, b []byte) error { return dlq.WriteMessages(c, kafka.Message{Value: b}) },
		MaxRetries: 0, // live is best-effort; offline is permanent
	}
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: cfg.KafkaBrokers, Topic: "notif.live", GroupID: "live-worker"})
	go func() {
		if err := w.Run(ctx, reader); err != nil {
			obs.Logger().Error("live-worker stopped", "err", err)
		}
	}()

	r := chi.NewRouter()
	r.Get("/v1/live/stream", hub.Handler(func(req *http.Request) string {
		return "user:" + req.URL.Query().Get("user_id")
	}))
	r.Handle("/metrics", obs.MetricsHandler())
	if err := runtimex.ServeHTTP(ctx, "live-worker", ":8082", r); err != nil {
		obs.Logger().Error("live-worker stopped", "err", err)
	}
}
