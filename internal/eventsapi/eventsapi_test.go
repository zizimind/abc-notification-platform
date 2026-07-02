package eventsapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zeeshan/abc-notify/internal/messages"
)

type fakeProducer struct{ evs []messages.NotificationEvent }

func (f *fakeProducer) Publish(_ context.Context, _ string, value []byte) error {
	e, err := messages.UnmarshalEvent(value)
	if err != nil {
		return err
	}
	f.evs = append(f.evs, e)
	return nil
}

func TestPostEventOpened(t *testing.T) {
	fp := &fakeProducer{}
	srv := NewServer(fp)
	req := httptest.NewRequest("POST", "/v1/events", strings.NewReader(`{"nid":"5:9:push","type":"opened"}`))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("code %d", rec.Code)
	}
	if len(fp.evs) != 1 || fp.evs[0].Type != "opened" || fp.evs[0].UserID != 9 {
		t.Fatalf("event = %+v", fp.evs)
	}
}

func TestPixelRecordsOpen(t *testing.T) {
	fp := &fakeProducer{}
	rec := httptest.NewRecorder()
	NewServer(fp).ServeHTTP(rec, httptest.NewRequest("GET", "/v1/events/pixel?nid=1:2:email", nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/gif" {
		t.Fatalf("pixel resp %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if len(fp.evs) != 1 || fp.evs[0].Type != "opened" {
		t.Fatalf("expected opened, got %+v", fp.evs)
	}
}

func TestClickRedirects(t *testing.T) {
	fp := &fakeProducer{}
	rec := httptest.NewRecorder()
	NewServer(fp).ServeHTTP(rec, httptest.NewRequest("GET", "/v1/events/click?nid=1:2:email&url=https://abc.net.au", nil))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://abc.net.au" {
		t.Fatalf("click resp %d loc=%s", rec.Code, rec.Header().Get("Location"))
	}
	if len(fp.evs) != 1 || fp.evs[0].Type != "clicked" {
		t.Fatalf("expected clicked, got %+v", fp.evs)
	}
}

func TestBadNIDRejected(t *testing.T) {
	fp := &fakeProducer{}
	rec := httptest.NewRecorder()
	NewServer(fp).ServeHTTP(rec, httptest.NewRequest("POST", "/v1/events", strings.NewReader(`{"nid":"bad","type":"opened"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad nid, got %d", rec.Code)
	}
}
