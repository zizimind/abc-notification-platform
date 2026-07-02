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

	VAPIDPublic   string
	VAPIDPrivate  string
	VAPIDSubject  string
	SMTPAddr      string
	MailFrom      string
	EventsBaseURL string
	EgressQPS     map[string]int

	// DebugAddr, when set (e.g. ":6060"), starts a pprof + /metrics server for
	// heap/CPU/goroutine profiling and Prometheus scraping. Empty disables it.
	DebugAddr string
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

		VAPIDPublic:   env("VAPID_PUBLIC", ""),
		VAPIDPrivate:  env("VAPID_PRIVATE", ""),
		VAPIDSubject:  env("VAPID_SUBJECT", "mailto:demo@abc.net.au"),
		SMTPAddr:      env("SMTP_ADDR", "localhost:1025"),
		MailFrom:      env("MAIL_FROM", "notify@abc.net.au"),
		EventsBaseURL: env("EVENTS_BASE_URL", "http://localhost:8085"),
		EgressQPS: map[string]int{
			"push":   envInt("EGRESS_QPS_PUSH", 1000),
			"live":   envInt("EGRESS_QPS_LIVE", 5000),
			"email":  envInt("EGRESS_QPS_EMAIL", 200),
			"mobile": envInt("EGRESS_QPS_MOBILE", 1000),
			"sms":    envInt("EGRESS_QPS_SMS", 100),
		},

		DebugAddr: env("DEBUG_ADDR", ""),
	}, nil
}

func (c *Config) QPS(channel string) int {
	if v, ok := c.EgressQPS[channel]; ok {
		return v
	}
	return 1000
}
