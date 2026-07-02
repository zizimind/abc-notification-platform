package main

import (
	"context"
	"net/http"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/dashboard"
	"github.com/zeeshan/abc-notify/internal/obs"
)

func main() {
	ctx := context.Background()
	cfg, _ := config.Load()
	if shutdown, err := obs.Init(ctx, "dashboard-api", cfg.OTelEndpoint); err == nil {
		defer shutdown(ctx)
	}
	opts, _ := clickhouse.ParseDSN(cfg.ClickHouseDSN)
	conn, err := clickhouse.Open(opts)
	if err != nil {
		panic(err)
	}
	obs.Logger().Info("dashboard-api listening", "addr", ":8090")
	http.ListenAndServe(":8090", dashboard.NewServer(conn))
}
