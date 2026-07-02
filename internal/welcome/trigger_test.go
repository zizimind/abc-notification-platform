package welcome

import (
	"context"
	"sync"
	"testing"

	"github.com/zeeshan/abc-notify/internal/events"
	"github.com/zeeshan/abc-notify/internal/messages"
)

type fakeSink struct {
	mu      sync.Mutex
	batches []messages.NotificationBatch
}

func (f *fakeSink) Send(_ context.Context, b messages.NotificationBatch) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.batches = append(f.batches, b)
	return nil
}

func TestHandleSignupEmitsSingleUserBatch(t *testing.T) {
	t.Parallel()
	sink := &fakeSink{}
	created, _ := events.UserEvent{Type: events.EventUserCreated, UserID: 4242}.Marshal()
	if err := HandleSignup(context.Background(), 7, created, sink); err != nil {
		t.Fatal(err)
	}
	if len(sink.batches) != 1 || sink.batches[0].CampaignID != 7 ||
		len(sink.batches[0].UserIDs) != 1 || sink.batches[0].UserIDs[0] != 4242 {
		t.Fatalf("expected one welcome batch for user 4242, got %+v", sink.batches)
	}
}

func TestHandleSignupIgnoresNonCreated(t *testing.T) {
	t.Parallel()
	sink := &fakeSink{}
	upd, _ := events.UserEvent{Type: events.EventPrefsUpdated, UserID: 1}.Marshal()
	if err := HandleSignup(context.Background(), 7, upd, sink); err != nil {
		t.Fatal(err)
	}
	if len(sink.batches) != 0 {
		t.Fatal("prefs update must not trigger a welcome")
	}
}
