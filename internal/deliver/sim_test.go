package deliver

import (
	"context"
	"testing"

	"github.com/zeeshan/abc-notify/internal/messages"
)

func TestSimAlwaysSucceeds(t *testing.T) {
	s := NewSim("mobile", 0)
	if s.Channel() != "mobile" {
		t.Fatal("channel")
	}
	for i := 0; i < 20; i++ {
		if err := s.Send(context.Background(), messages.ChannelMessage{UserID: int64(i)}); err != nil {
			t.Fatalf("failRate 0 should never fail: %v", err)
		}
	}
}

func TestSimAlwaysFails(t *testing.T) {
	s := NewSim("sms", 1)
	if err := s.Send(context.Background(), messages.ChannelMessage{UserID: 1}); err == nil {
		t.Fatal("failRate 1 should always fail")
	}
	if _, ok := AsPermanent(s.Send(context.Background(), messages.ChannelMessage{UserID: 1})); ok {
		t.Fatal("simulated failure must be transient (retryable), not permanent")
	}
}
