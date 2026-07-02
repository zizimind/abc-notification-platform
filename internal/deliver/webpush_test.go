package deliver

import (
	"testing"

	"github.com/zeeshan/abc-notify/internal/messages"
)

func TestClassifyPush(t *testing.T) {
	if err := classifyPush(201); err != nil {
		t.Fatalf("201 should be success, got %v", err)
	}
	if p, ok := AsPermanent(classifyPush(410)); !ok || p.Reason != "expired" {
		t.Fatalf("410 should be permanent expired, got %v", classifyPush(410))
	}
	if p, ok := AsPermanent(classifyPush(404)); !ok || p.Reason != "expired" {
		t.Fatalf("404 should be permanent expired")
	}
	if err := classifyPush(500); err == nil {
		t.Fatal("500 should be a (transient) error")
	}
	if _, ok := AsPermanent(classifyPush(500)); ok {
		t.Fatal("500 must NOT be permanent (so it retries)")
	}
}

func TestWebPushChannel(t *testing.T) {
	if NewWebPush("p", "k", "mailto:x@y").Channel() != "push" {
		t.Fatal("channel should be push")
	}
}

var _ = messages.ChannelMessage{}
