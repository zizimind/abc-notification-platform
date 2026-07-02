package deliver

import (
	"context"
	"errors"
	"testing"

	"github.com/zeeshan/abc-notify/internal/messages"
)

type fakeSender struct {
	ch  string
	err error
	n   int
}

func (f *fakeSender) Channel() string { return f.ch }
func (f *fakeSender) Send(context.Context, messages.ChannelMessage) error {
	f.n++
	return f.err
}

func collect(s Sender, prune func(context.Context, messages.ChannelMessage)) (*Worker, *[]messages.NotificationEvent, *[][]byte) {
	var evs []messages.NotificationEvent
	var dlq [][]byte
	w := &Worker{
		Sender:     s,
		Emit:       func(_ context.Context, e messages.NotificationEvent) error { evs = append(evs, e); return nil },
		DLQ:        func(_ context.Context, b []byte) error { dlq = append(dlq, b); return nil },
		Prune:      prune,
		MaxRetries: 2,
	}
	return w, &evs, &dlq
}

var okRaw = []byte(`{"campaign_id":1,"user_id":2,"channel":"push","token":"t","payload":{"title":"h"}}`)

func types(evs []messages.NotificationEvent) (out []string) {
	for _, e := range evs {
		out = append(out, e.Type)
	}
	return
}

func TestSuccessEmitsSentThenDelivered(t *testing.T) {
	w, evs, dlq := collect(&fakeSender{ch: "push"}, nil)
	if err := w.Handle(context.Background(), okRaw); err != nil {
		t.Fatal(err)
	}
	if got := types(*evs); len(got) != 2 || got[0] != messages.EventSent || got[1] != messages.EventDelivered {
		t.Fatalf("events = %v", got)
	}
	if len(*dlq) != 0 {
		t.Fatal("no DLQ on success")
	}
}

func TestPermanentErrorEmitsFailedAndPrunes(t *testing.T) {
	pruned := 0
	w, evs, dlq := collect(&fakeSender{ch: "push", err: &Permanent{Reason: "expired"}},
		func(context.Context, messages.ChannelMessage) { pruned++ })
	_ = w.Handle(context.Background(), okRaw)
	got := types(*evs)
	if got[len(got)-1] != messages.EventFailed || (*evs)[len(*evs)-1].Reason != "expired" {
		t.Fatalf("expected failed:expired, got %v", got)
	}
	if pruned != 1 || len(*dlq) != 0 {
		t.Fatalf("prune=%d dlq=%d (expected 1, 0)", pruned, len(*dlq))
	}
}

func TestTransientExhaustedGoesToDLQ(t *testing.T) {
	fs := &fakeSender{ch: "push", err: errors.New("boom")}
	w, evs, dlq := collect(fs, nil)
	_ = w.Handle(context.Background(), okRaw)
	if len(*dlq) != 1 {
		t.Fatalf("expected 1 DLQ, got %d", len(*dlq))
	}
	if fs.n != 3 { // 1 + MaxRetries(2)
		t.Fatalf("expected 3 attempts, got %d", fs.n)
	}
	if got := types(*evs); got[len(got)-1] != messages.EventFailed {
		t.Fatalf("expected trailing failed, got %v", got)
	}
}

func TestBadPayloadGoesToDLQ(t *testing.T) {
	w, evs, dlq := collect(&fakeSender{ch: "push"}, nil)
	_ = w.Handle(context.Background(), []byte("not json"))
	if len(*dlq) != 1 || len(*evs) != 0 {
		t.Fatalf("bad payload: dlq=%d evs=%d", len(*dlq), len(*evs))
	}
}
