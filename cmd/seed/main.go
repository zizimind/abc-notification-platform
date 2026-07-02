package main

import (
	"context"
	"flag"
	"strings"

	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/seeder"
)

func main() {
	count := flag.Int64("users", 50000000, "number of users to seed")
	countries := flag.String("countries", "AU,NZ", "comma-separated country pool")
	products := flag.String("products", "iview,news,sport", "comma-separated product pool")
	flag.Parse()
	cfg, _ := config.Load()
	err := seeder.Run(context.Background(), seeder.Options{
		Count: *count, Countries: strings.Split(*countries, ","),
		Products: strings.Split(*products, ","), ClickHouseDSN: cfg.ClickHouseDSN,
	})
	if err != nil {
		panic(err)
	}
	obs.Logger().Info("seed complete", "users", *count)
}
