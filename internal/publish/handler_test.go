//go:build integration

package publish

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/ratelimit"
)

type fakePublisher struct{ published []messages.CampaignCreated }

func (f *fakePublisher) Publish(_ context.Context, ev messages.CampaignCreated) error {
	f.published = append(f.published, ev)
	return nil
}

func newTestServer(t *testing.T) (http.Handler, *fakePublisher) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	rdb.FlushDB(context.Background())
	st, err := campaign.New(context.Background(), "postgres://abc:abc@localhost:5432/notify?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	pub := &fakePublisher{}
	return NewServer(Deps{Store: st, Redis: rdb, Limiter: ratelimit.NewLimiter(rdb), Publisher: pub}), pub
}

func TestCreateCampaignValidatesSegment(t *testing.T) {
	srv, pub := newTestServer(t)
	// unknown field -> 400
	bad := `{"product":"iview","title":"x","channels":["push"],"segment":{"field":"password","op":"=","value":"y"}}`
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("POST", "/v1/campaigns", strings.NewReader(bad)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad segment: want 400, got %d", rec.Code)
	}
	// valid -> 201 + published event
	good := `{"product":"iview","title":"New episode","channels":["push"],"priority":"high","segment":{"field":"product","op":"has","value":"iview"}}`
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/campaigns", strings.NewReader(good))
	req.Header.Set("Idempotency-Key", "camp-1")
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("valid campaign: want 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	if len(pub.published) != 1 || pub.published[0].Priority != messages.PriorityHigh {
		t.Fatalf("expected 1 high-priority published event, got %+v", pub.published)
	}
}
