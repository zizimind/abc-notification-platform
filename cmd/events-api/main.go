package main

import (
	"context"

	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/eventsapi"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/runtimex"
)

type kafkaProducer struct{ w *kafka.Writer }

func (k kafkaProducer) Publish(ctx context.Context, key string, value []byte) error {
	return k.w.WriteMessages(ctx, kafka.Message{Key: []byte(key), Value: value})
}

func main() {
	ctx, stop := runtimex.SignalContext()
	defer stop()
	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	if shutdown, err := obs.Init(ctx, "events-api", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	w := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notification.events", AllowAutoTopicCreation: true}
	srv := eventsapi.NewServer(kafkaProducer{w: w})
	if err := runtimex.ServeHTTP(ctx, "events-api", ":8085", srv); err != nil {
		obs.Logger().Error("events-api stopped", "err", err)
	}
}
