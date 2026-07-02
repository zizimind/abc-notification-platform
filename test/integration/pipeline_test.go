//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

// Requires: docker compose up, connector registered, iam-api + sync-worker running.
func TestSignupPropagatesToClickHouse(t *testing.T) {
	email := fmt.Sprintf("e2e%d@abc.net.au", time.Now().UnixNano())
	body := fmt.Sprintf(`{"email":%q,"password":"pw","country":"AU","app_version":"4.2","products":["iview"]}`, email)
	req, _ := http.NewRequest("POST", "http://localhost:8080/v1/signup", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", email)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("signup request failed (is iam-api on :8080?): %v", err)
	}
	if res.StatusCode != 201 {
		t.Fatalf("signup: expected 201, got %d", res.StatusCode)
	}
	// The DB is seeded, so a country-wide count would pass trivially. Assert the
	// *specific* new user propagates, which actually exercises the CDC pipeline.
	var out struct {
		UserID int64 `json:"user_id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || out.UserID == 0 {
		t.Fatalf("could not read new user_id: err=%v body=%+v", err, out)
	}

	opts, _ := clickhouse.ParseDSN("clickhouse://localhost:9000/default")
	conn, _ := clickhouse.Open(opts)
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		var n uint64
		conn.QueryRow(context.Background(),
			"SELECT count() FROM users_attr WHERE user_id=?", out.UserID).Scan(&n)
		if n > 0 {
			return // propagated
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("user %d did not propagate to ClickHouse within 30s", out.UserID)
}
