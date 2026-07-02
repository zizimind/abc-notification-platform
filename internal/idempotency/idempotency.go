package idempotency

import (
	"bytes"
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type capture struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (c *capture) WriteHeader(s int)           { c.status = s; c.ResponseWriter.WriteHeader(s) }
func (c *capture) Write(b []byte) (int, error) { c.body.Write(b); return c.ResponseWriter.Write(b) }

func Middleware(rdb *redis.Client, ttl time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}
			ctx := context.Background()
			redisKey := "idem:" + key
			if cached, err := rdb.Get(ctx, redisKey).Result(); err == nil {
				parts := strings.SplitN(cached, "\n", 2)
				code, _ := strconv.Atoi(parts[0])
				w.WriteHeader(code)
				if len(parts) == 2 {
					w.Write([]byte(parts[1]))
				}
				return
			}
			c := &capture{ResponseWriter: w, status: 200}
			next.ServeHTTP(c, r)
			rdb.Set(ctx, redisKey, strconv.Itoa(c.status)+"\n"+c.body.String(), ttl)
		})
	}
}
