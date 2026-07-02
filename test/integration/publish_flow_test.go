//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
)

// Requires: docker compose up; migrations applied; seeded users_attr;
// push-api + resolver + orchestrator running.
func TestPublishResolvesAndFansOut(t *testing.T) {
	body, _ := json.Marshal(map[string]any{
		"product": "iview", "title": "E2E episode", "channels": []string{"push"},
		"priority": "high", // bypass quiet hours so we can assert immediate fan-out
		"segment":  map[string]any{"field": "product", "op": "has", "value": "iview"},
	})
	req, _ := http.NewRequest("POST", "http://localhost:8081/v1/campaigns", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "e2e-"+time.Now().Format(time.RFC3339Nano))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("publish request failed (is push-api on :8081?): %v", err)
	}
	if res.StatusCode != 201 {
		t.Fatalf("publish: expected 201, got %d", res.StatusCode)
	}

	// consume notif.push; expect at least one message within 30s
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"}, Topic: "notif.push", GroupID: "e2e-test",
	})
	defer r.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := r.ReadMessage(ctx); err != nil {
		t.Fatalf("expected a notif.push message within 30s: %v", err)
	}
}
