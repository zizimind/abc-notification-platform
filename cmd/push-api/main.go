package main

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/publish"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
)

type kafkaPublisher struct{ w *kafka.Writer }

func (k kafkaPublisher) Publish(ctx context.Context, ev messages.CampaignCreated) error {
	raw, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	return k.w.WriteMessages(ctx, kafka.Message{Value: raw})
}

func main() {
	ctx := context.Background()
	cfg, _ := config.Load()
	if shutdown, err := obs.Init(ctx, "push-api", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	st, err := campaign.New(ctx, cfg.PostgresDSN)
	if err != nil {
		panic(err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	pub := kafkaPublisher{w: &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "campaign.created", AllowAutoTopicCreation: true}}
	srv := publish.NewServer(publish.Deps{Store: st, Redis: rdb, Limiter: ratelimit.NewLimiter(rdb), Publisher: pub})
	obs.Logger().Info("push-api listening", "addr", ":8081")
	_ = http.ListenAndServe(":8081", srv)
}
