//go:build integration

package httpapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
	"github.com/zeeshan/abc-notify/internal/store"
)

func newTestServer(t *testing.T) http.Handler {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	rdb.FlushDB(context.Background())
	st, err := store.New(context.Background(), "postgres://abc:abc@localhost:5432/notify?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	return NewServer(Deps{Store: st, Redis: rdb, Limiter: ratelimit.NewLimiter(rdb)})
}

func testRedis(t *testing.T) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}
