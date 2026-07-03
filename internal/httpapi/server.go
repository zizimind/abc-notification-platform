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
	Store       *store.Store
	Redis       *redis.Client
	Limiter     *ratelimit.Limiter
	VAPIDPublic string
	Notifier    Notifier // optional; enables POST /v1/push/test
}

func NewServer(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, PATCH, OPTIONS")
			if req.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, req)
		})
	})
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Get("/readyz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ready")) })
	r.Handle("/metrics", obs.MetricsHandler())

	idem := idempotency.Middleware(d.Redis, 10*time.Minute)
	r.With(idem).Post("/v1/signup", signupHandler(d))
	r.Post("/v1/push/subscribe", pushSubscribeHandler(d))
	r.Get("/v1/push/vapid-public-key", vapidPublicKeyHandler(d))
	r.Post("/v1/push/test", pushTestHandler(d))
	return r
}
