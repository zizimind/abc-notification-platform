package deliver

import (
	"context"
	"testing"

	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/sse"
)

func TestLiveDeliversWhenConnected(t *testing.T) {
	h := sse.NewHub()
	_, cancel := h.Subscribe("user:5")
	defer cancel()
	l := NewLive(h)
	if err := l.Send(context.Background(), messages.ChannelMessage{UserID: 5, Channel: "live", Payload: messages.Payload{Title: "hi"}}); err != nil {
		t.Fatalf("connected user should deliver: %v", err)
	}
}

func TestLiveOfflineIsPermanent(t *testing.T) {
	l := NewLive(sse.NewHub())
	err := l.Send(context.Background(), messages.ChannelMessage{UserID: 6, Channel: "live"})
	if p, ok := AsPermanent(err); !ok || p.Reason != "offline" {
		t.Fatalf("offline user should be permanent:offline, got %v", err)
	}
}
