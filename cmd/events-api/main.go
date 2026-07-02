package main

import (
	"context"
	"net/http"

	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/eventsapi"
	"github.com/zeeshan/abc-notify/internal/obs"
)

type kafkaProducer struct{ w *kafka.Writer }

func (k kafkaProducer) Publish(ctx context.Context, key string, value []byte) error {
	return k.w.WriteMessages(ctx, kafka.Message{Key: []byte(key), Value: value})
}

func main() {
	ctx := context.Background()
	cfg, _ := config.Load()
	if shutdown, err := obs.Init(ctx, "events-api", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	w := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notification.events", AllowAutoTopicCreation: true}
	srv := eventsapi.NewServer(kafkaProducer{w: w})
	obs.Logger().Info("events-api listening", "addr", ":8085")
	http.ListenAndServe(":8085", srv)
}
