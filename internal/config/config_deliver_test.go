package config

import "testing"

func TestDeliverDefaults(t *testing.T) {
	c, _ := Load()
	if c.SMTPAddr != "localhost:1025" {
		t.Fatalf("SMTPAddr = %q", c.SMTPAddr)
	}
	if c.EventsBaseURL == "" || c.VAPIDSubject == "" {
		t.Fatal("expected non-empty EventsBaseURL and VAPIDSubject defaults")
	}
	if c.QPS("push") != 1000 {
		t.Fatalf("default push QPS = %d", c.QPS("push"))
	}
}
