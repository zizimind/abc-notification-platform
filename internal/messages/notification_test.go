package messages

import (
	"testing"
	"time"
)

func TestNIDRoundTrip(t *testing.T) {
	m := ChannelMessage{CampaignID: 7, UserID: 42, Channel: "push"}
	if m.NID() != "7:42:push" {
		t.Fatalf("nid = %q", m.NID())
	}
	c, u, ch, err := ParseNID("7:42:push")
	if err != nil || c != 7 || u != 42 || ch != "push" {
		t.Fatalf("parse: c=%d u=%d ch=%q err=%v", c, u, ch, err)
	}
}

func TestChannelUnmarshalAndEvent(t *testing.T) {
	raw := []byte(`{"campaign_id":7,"user_id":42,"channel":"email","token":"tok","payload":{"title":"Hi","product":"iview","body":"b"}}`)
	m, err := UnmarshalChannel(raw)
	if err != nil || m.UserID != 42 || m.Payload.Title != "Hi" {
		t.Fatalf("unmarshal: %+v err=%v", m, err)
	}
	e := m.Event(EventDelivered, "")
	if e.NID != "7:42:email" || e.Type != EventDelivered || e.Channel != "email" {
		t.Fatalf("event: %+v", e)
	}
	e.TS = time.Unix(1, 0)
	b, _ := e.Marshal()
	back, err := UnmarshalEvent(b)
	if err != nil || back.NID != e.NID || back.Type != EventDelivered {
		t.Fatalf("event roundtrip: %+v err=%v", back, err)
	}
}

func TestParseNIDRejectsGarbage(t *testing.T) {
	if _, _, _, err := ParseNID("nope"); err == nil {
		t.Fatal("expected error on malformed nid")
	}
}
