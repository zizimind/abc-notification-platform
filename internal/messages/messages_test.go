package messages

import (
	"encoding/json"
	"testing"
)

func TestChannelMessageRoundTrip(t *testing.T) {
	t.Parallel()
	in := ChannelMessage{
		CampaignID: 7, UserID: 42, Channel: "push", Token: "tok",
		Payload: Payload{Title: "New episode", Product: "iview", Body: "Bluey S3E12"},
	}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out ChannelMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out != in {
		t.Fatalf("round trip mismatch:\n got %+v\nwant %+v", out, in)
	}
}

func TestBatchRejectsOversized(t *testing.T) {
	t.Parallel()
	ids := make([]int64, MaxBatchIDs+1)
	if err := (NotificationBatch{CampaignID: 1, UserIDs: ids}).Validate(); err == nil {
		t.Fatal("expected error for batch larger than MaxBatchIDs")
	}
}
