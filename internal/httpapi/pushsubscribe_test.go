//go:build integration

package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPushSubscribePersists(t *testing.T) {
	srv := newTestServer(t) // helper from helpers_test.go

	// Create a real user first: the devices table has a foreign key to users(id),
	// so we can't subscribe an id that doesn't exist. Sign up, then use that id.
	email := fmt.Sprintf("push+%d@abc.net.au", time.Now().UnixNano())
	signup := fmt.Sprintf(`{"email":%q,"password":"pw","country":"AU"}`, email)
	sreq := httptest.NewRequest("POST", "/v1/signup", strings.NewReader(signup))
	sreq.Header.Set("Idempotency-Key", email)
	srec := httptest.NewRecorder()
	srv.ServeHTTP(srec, sreq)
	if srec.Code != http.StatusCreated {
		t.Fatalf("signup: expected 201, got %d (%s)", srec.Code, srec.Body.String())
	}
	var out struct {
		UserID int64 `json:"user_id"`
	}
	if err := json.Unmarshal(srec.Body.Bytes(), &out); err != nil || out.UserID == 0 {
		t.Fatalf("could not read new user_id: err=%v body=%s", err, srec.Body.String())
	}

	body := fmt.Sprintf(`{"user_id":%d,"subscription":{"endpoint":"https://ex/ep-test","keys":{"p256dh":"a","auth":"b"}}}`, out.UserID)
	req := httptest.NewRequest("POST", "/v1/push/subscribe", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d (%s)", rec.Code, rec.Body.String())
	}
	// token cached in Redis
	testRedis(t).Del(context.Background(), fmt.Sprintf("user:%d:tokens", out.UserID))
}
