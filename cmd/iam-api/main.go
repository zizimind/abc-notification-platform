package main

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/httpapi"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
	"github.com/zeeshan/abc-notify/internal/runtimex"
	"github.com/zeeshan/abc-notify/internal/store"
)

// kafkaNotifier produces a channel message directly to its topic (used by the
// demo /v1/push/test endpoint).
type kafkaNotifier struct{ w *kafka.Writer }

func (n kafkaNotifier) Publish(ctx context.Context, topic string, m messages.ChannelMessage) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return n.w.WriteMessages(ctx, kafka.Message{Topic: topic, Value: raw})
}

func main() {
	ctx, stop := runtimex.SignalContext()
	defer stop()
	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	if shutdown, err := obs.Init(ctx, "iam-api", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	st, err := store.New(ctx, cfg.PostgresDSN)
	if err != nil {
		panic(err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	notifier := kafkaNotifier{w: &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), AllowAutoTopicCreation: true}}
	srv := httpapi.NewServer(httpapi.Deps{
		Store: st, Redis: rdb, Limiter: ratelimit.NewLimiter(rdb),
		VAPIDPublic: cfg.VAPIDPublic, Notifier: notifier,
	})
	if err := runtimex.ServeHTTP(ctx, "iam-api", ":8080", srv); err != nil {
		obs.Logger().Error("iam-api stopped", "err", err)
	}
}
