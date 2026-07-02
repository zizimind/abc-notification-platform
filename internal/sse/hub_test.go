package sse

import (
	"testing"
	"time"
)

func TestHubPublishToSubscriber(t *testing.T) {
	h := NewHub()
	ch, cancel := h.Subscribe("user:1")
	defer cancel()
	if n := h.Publish("user:1", []byte("hello")); n != 1 {
		t.Fatalf("expected 1 receiver, got %d", n)
	}
	select {
	case got := <-ch:
		if string(got) != "hello" {
			t.Fatalf("got %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("no message received")
	}
}

func TestHubNoSubscriber(t *testing.T) {
	h := NewHub()
	if n := h.Publish("user:2", []byte("x")); n != 0 {
		t.Fatalf("expected 0 receivers, got %d", n)
	}
}
