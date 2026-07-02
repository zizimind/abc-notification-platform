package main

import (
	"context"
	"net/http"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/httpapi"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
	"github.com/zeeshan/abc-notify/internal/store"
)

func main() {
	ctx := context.Background()
	cfg, _ := config.Load()
	shutdown, err := obs.Init(ctx, "iam-api", cfg.OTelEndpoint)
	if err == nil {
		defer shutdown(ctx)
	}
	st, err := store.New(ctx, cfg.PostgresDSN)
	if err != nil {
		panic(err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	srv := httpapi.NewServer(httpapi.Deps{Store: st, Redis: rdb, Limiter: ratelimit.NewLimiter(rdb), VAPIDPublic: cfg.VAPIDPublic})
	obs.Logger().Info("iam-api listening", "addr", ":8080")
	http.ListenAndServe(":8080", srv)
}
