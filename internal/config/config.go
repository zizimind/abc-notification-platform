package config

import (
	"os"
	"strconv"
)

type Config struct {
	PostgresDSN   string
	RedisAddr     string
	KafkaBrokers  []string
	ClickHouseDSN string
	OTelEndpoint  string

	OrchestratorConcurrency int
	SchedulerBuckets        int
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func Load() (*Config, error) {
	return &Config{
		PostgresDSN:   env("POSTGRES_DSN", "postgres://abc:abc@localhost:5432/notify?sslmode=disable"),
		RedisAddr:     env("REDIS_ADDR", "localhost:6379"),
		KafkaBrokers:  []string{env("KAFKA_BROKER", "localhost:9092")},
		ClickHouseDSN: env("CLICKHOUSE_DSN", "clickhouse://localhost:9000/default"),
		OTelEndpoint:  env("OTEL_ENDPOINT", "localhost:4318"),

		OrchestratorConcurrency: envInt("ORCH_CONCURRENCY", 32),
		SchedulerBuckets:        envInt("SCHEDULER_BUCKETS", 64),
	}, nil
}
