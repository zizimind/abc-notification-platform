package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/idempotency"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
	"github.com/zeeshan/abc-notify/internal/store"
)

type Deps struct {
	Store   *store.Store
	Redis   *redis.Client
	Limiter *ratelimit.Limiter
}

func NewServer(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Get("/readyz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ready")) })
	r.Handle("/metrics", obs.MetricsHandler())

	idem := idempotency.Middleware(d.Redis, 10*time.Minute)
	r.With(idem).Post("/v1/signup", signupHandler(d))
	return r
}
