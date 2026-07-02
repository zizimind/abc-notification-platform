package publish

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/idempotency"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
)

type Deps struct {
	Store     *campaign.Store
	Redis     *redis.Client
	Limiter   *ratelimit.Limiter
	Publisher Publisher
}

func NewServer(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	r.Get("/readyz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ready")) })
	r.Handle("/metrics", obs.MetricsHandler())

	idem := idempotency.Middleware(d.Redis, 10*time.Minute)
	r.With(idem).Post("/v1/campaigns", createHandler(d))
	r.Get("/v1/campaigns/{id}", getHandler(d))
	return r
}
