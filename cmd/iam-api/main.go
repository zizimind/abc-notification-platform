package main

import (
	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/httpapi"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
	"github.com/zeeshan/abc-notify/internal/runtimex"
	"github.com/zeeshan/abc-notify/internal/store"
)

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
	srv := httpapi.NewServer(httpapi.Deps{Store: st, Redis: rdb, Limiter: ratelimit.NewLimiter(rdb), VAPIDPublic: cfg.VAPIDPublic})
	if err := runtimex.ServeHTTP(ctx, "iam-api", ":8080", srv); err != nil {
		obs.Logger().Error("iam-api stopped", "err", err)
	}
}
