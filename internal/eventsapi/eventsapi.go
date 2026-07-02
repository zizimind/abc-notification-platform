package eventsapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
)

type Producer interface {
	Publish(ctx context.Context, key string, value []byte) error
}

// 1x1 transparent GIF.
var pixelGIF, _ = base64.StdEncoding.DecodeString("R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7")

func NewServer(p Producer) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Handle("/metrics", obs.MetricsHandler())

	r.Post("/v1/events", func(w http.ResponseWriter, req *http.Request) {
		var body struct{ NID, Type string }
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		if err := publish(req.Context(), p, body.NID, body.Type, ""); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	r.Get("/v1/events/pixel", func(w http.ResponseWriter, req *http.Request) {
		_ = publish(req.Context(), p, req.URL.Query().Get("nid"), messages.EventOpened, "email_pixel")
		w.Header().Set("Content-Type", "image/gif")
		w.Write(pixelGIF)
	})

	r.Get("/v1/events/click", func(w http.ResponseWriter, req *http.Request) {
		_ = publish(req.Context(), p, req.URL.Query().Get("nid"), messages.EventClicked, "email_click")
		dst := req.URL.Query().Get("url")
		if dst == "" {
			dst = "/"
		}
		http.Redirect(w, req, dst, http.StatusFound)
	})
	return r
}

func publish(ctx context.Context, p Producer, nid, typ, reason string) error {
	c, u, ch, err := messages.ParseNID(nid)
	if err != nil {
		return err
	}
	e := messages.NotificationEvent{
		NID: nid, CampaignID: c, UserID: u, Channel: ch, Type: typ, Reason: reason, TS: time.Now(),
	}
	b, _ := e.Marshal()
	return p.Publish(ctx, nid, b)
}
