package main

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"

	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/runtimex"
	"github.com/zeeshan/abc-notify/internal/welcome"
)

type kafkaSink struct{ w *kafka.Writer }

func (k kafkaSink) Send(ctx context.Context, b messages.NotificationBatch) error {
	if err := b.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return k.w.WriteMessages(ctx, kafka.Message{Value: raw})
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	if shutdown, err := obs.Init(ctx, "welcome", cfg.OTelEndpoint); err == nil {
		defer shutdown(context.Background())
	}
	st, err := campaign.New(ctx, cfg.PostgresDSN)
	if err != nil {
		obs.Logger().Error("welcome: store", "err", err)
		os.Exit(1)
	}
	welcomeID, err := welcome.EnsureCampaign(ctx, st)
	if err != nil {
		obs.Logger().Error("welcome: ensure campaign", "err", err)
		os.Exit(1)
	}
	sink := kafkaSink{w: &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notifications", AllowAutoTopicCreation: true}}
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: cfg.KafkaBrokers, Topic: "user.events", GroupID: "welcome"})
	defer r.Close()

	obs.Logger().Info("welcome trigger started", "welcome_campaign", welcomeID)
	for {
		m, err := r.FetchMessage(ctx)
		if err != nil {
			return
		}
		if err := welcome.HandleSignup(ctx, welcomeID, m.Value, sink); err != nil {
			obs.Logger().Error("welcome: handle signup", "err", err)
		}
		_ = r.CommitMessages(ctx, m)
	}
}
