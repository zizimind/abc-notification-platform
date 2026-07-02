//go:build integration

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSignupRateLimited(t *testing.T) {
	srv := newTestServer(t)
	body := `{"email":"a@b.com","password":"pw","country":"AU","products":["iview"]}`

	var last int
	for i := 0; i < 7; i++ {
		req := httptest.NewRequest("POST", "/v1/signup", strings.NewReader(body))
		req.RemoteAddr = "10.0.0.9:1234"
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		last = rec.Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding signup limit, got %d", last)
	}
}
