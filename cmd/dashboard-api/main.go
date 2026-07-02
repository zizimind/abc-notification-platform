package main

import (
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/dashboard"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/runtimex"
)

func main() {
	ctx, stop := runtimex.SignalContext()
	defer stop()
	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	if shutdown, err := obs.Init(ctx, "dashboard-api", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	opts, _ := clickhouse.ParseDSN(cfg.ClickHouseDSN)
	conn, err := clickhouse.Open(opts)
	if err != nil {
		panic(err)
	}
	if err := runtimex.ServeHTTP(ctx, "dashboard-api", ":8090", dashboard.NewServer(conn)); err != nil {
		obs.Logger().Error("dashboard-api stopped", "err", err)
	}
}
