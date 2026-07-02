//go:build integration

package idempotency

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestReplaysCachedResponse(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	rdb.Del(t.Context(), "idem:key-1")

	calls := 0
	h := Middleware(rdb, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(201)
		io.WriteString(w, "created")
	}))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("POST", "/v1/signup", nil)
		req.Header.Set("Idempotency-Key", "key-1")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 201 || rec.Body.String() != "created" {
			t.Fatalf("call %d: got %d %q", i, rec.Code, rec.Body.String())
		}
	}
	if calls != 1 {
		t.Fatalf("handler should run once, ran %d times", calls)
	}
}
