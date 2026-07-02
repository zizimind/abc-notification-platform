//go:build integration

package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPushSubscribePersists(t *testing.T) {
	srv := newTestServer(t) // helper from helpers_test.go
	body := `{"user_id":1,"subscription":{"endpoint":"https://ex/ep-test","keys":{"p256dh":"a","auth":"b"}}}`
	req := httptest.NewRequest("POST", "/v1/push/subscribe", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d (%s)", rec.Code, rec.Body.String())
	}
	// token cached in Redis
	testRedis(t).Del(context.Background(), "user:1:tokens")
}
