package main

import (
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/runtimex"
	syncpkg "github.com/zeeshan/abc-notify/internal/sync"
)

func main() {
	ctx, stop := runtimex.SignalContext()
	defer stop()
	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	shutdown, err := obs.Init(ctx, "sync-worker", cfg.OTelEndpoint)
	if err == nil {
		defer shutdown(ctx)
	}
	ch, err := syncpkg.NewCHWriter(ctx, cfg.ClickHouseDSN, 10000, time.Second)
	if err != nil {
		panic(err)
	}
	cache := syncpkg.NewCache(redis.NewClient(&redis.Options{Addr: cfg.RedisAddr}), 24*time.Hour)
	dlq := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "user.events.dlq"}
	obs.Logger().Info("sync-worker started")
	syncpkg.Run(ctx, cfg.KafkaBrokers, ch, cache, dlq)
}
