//go:build integration

package deliver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/zeeshan/abc-notify/internal/messages"
)

func TestRenderEmailHasPixelAndClick(t *testing.T) {
	html := renderEmail("1:2:email", "http://localhost:8085", messages.Payload{Title: "Hi", Body: "Watch"})
	if !strings.Contains(html, "/v1/events/pixel?nid=1:2:email") {
		t.Fatal("missing tracking pixel")
	}
	if !strings.Contains(html, "/v1/events/click?nid=1:2:email") {
		t.Fatal("missing click wrapper")
	}
}

// Requires Mailhog up (docker compose up -d mailhog).
func TestEmailDeliversToMailhog(t *testing.T) {
	e := NewEmail("localhost:1025", "notify@abc.net.au", "http://localhost:8085")
	m := messages.ChannelMessage{CampaignID: 1, UserID: 999001, Channel: "email",
		Payload: messages.Payload{Title: "Integration", Body: "hello"}}
	if err := e.Send(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get("http://localhost:8025/api/v2/search?kind=to&query=user999001@demo.abc")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct{ Total int }
	json.NewDecoder(resp.Body).Decode(&out)
	if out.Total < 1 {
		t.Fatalf("expected >=1 message in Mailhog, got %d", out.Total)
	}
}
