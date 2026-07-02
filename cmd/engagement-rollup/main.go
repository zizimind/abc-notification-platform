package main

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/measure"
	"github.com/zeeshan/abc-notify/internal/obs"
)

func main() {
	ctx := context.Background()
	cfg, _ := config.Load()
	opts, _ := clickhouse.ParseDSN(cfg.ClickHouseDSN)
	conn, err := clickhouse.Open(opts)
	if err != nil {
		panic(err)
	}
	n, err := measure.RollupEngagement(ctx, conn)
	if err != nil {
		panic(err)
	}
	obs.Logger().Info("engagement rollup complete", "users", n)
}
