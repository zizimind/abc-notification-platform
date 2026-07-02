//go:build integration

package campaign

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/zeeshan/abc-notify/internal/messages"
)

const testDSN = "postgres://abc:abc@localhost:5432/notify?sslmode=disable"

func TestCreateAndStatusTransition(t *testing.T) {
	ctx := context.Background()
	st, err := New(ctx, testDSN)
	if err != nil {
		t.Fatal(err)
	}
	id, err := st.Create(ctx, CreateInput{
		Product: "iview", Title: "New episode",
		SegmentJSON: json.RawMessage(`{"field":"product","op":"has","value":"iview"}`),
		Channels:    []string{"push", "live"}, Priority: messages.PriorityHigh,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetStatus(ctx, id, StatusResolved); err != nil {
		t.Fatal(err)
	}
	got, err := st.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusResolved || got.Priority != messages.PriorityHigh {
		t.Fatalf("unexpected campaign: %+v", got)
	}
}
