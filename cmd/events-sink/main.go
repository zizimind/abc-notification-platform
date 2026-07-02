package main

import (
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/measure"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/runtimex"
)

func main() {
	ctx, stop := runtimex.SignalContext()
	defer stop()
	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	if shutdown, err := obs.Init(ctx, "events-sink", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	ch, err := measure.NewCHWriter(ctx, cfg.ClickHouseDSN, 10000, time.Second)
	if err != nil {
		panic(err)
	}
	st := measure.NewStatus(redis.NewClient(&redis.Options{Addr: cfg.RedisAddr}), 72*time.Hour)
	dlq := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notification.events.dlq", AllowAutoTopicCreation: true}
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: cfg.KafkaBrokers, Topic: "notification.events", GroupID: "events-sink"})
	obs.Logger().Info("events-sink started")
	measure.Run(ctx, reader, ch, st, dlq)
}
