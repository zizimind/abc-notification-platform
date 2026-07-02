// Package publish is the campaign write API: validate, persist, emit.
package publish

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/segment"
)

// Publisher emits campaign.created after the row is persisted.
type Publisher interface {
	Publish(ctx context.Context, ev messages.CampaignCreated) error
}

type createReq struct {
	Product  string            `json:"product"`
	Title    string            `json:"title"`
	Channels []string          `json:"channels"`
	Priority messages.Priority `json:"priority"`
	Segment  json.RawMessage   `json:"segment"`
}

func (r createReq) validate() error {
	switch {
	case r.Product == "":
		return errors.New("product is required")
	case r.Title == "":
		return errors.New("title is required")
	case len(r.Channels) == 0:
		return errors.New("at least one channel is required")
	case len(r.Segment) == 0:
		return errors.New("segment is required")
	default:
		return nil
	}
}

func createHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ok, retry, err := d.Limiter.Allow(ctx, "rl:campaign:"+clientIP(r), 30, time.Minute)
		if err != nil {
			http.Error(w, "rate limiter error", http.StatusServiceUnavailable)
			return
		}
		if !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		var req createReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if err := req.validate(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Validate the segment compiles against the whitelist BEFORE persisting.
		if _, _, err := segment.Compile(req.Segment, segment.DefaultRegistry()); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		id, err := d.Store.Create(ctx, campaign.CreateInput{
			Product: req.Product, Title: req.Title, SegmentJSON: req.Segment,
			Channels: req.Channels, Priority: req.Priority,
		})
		if err != nil {
			http.Error(w, "persist failed", http.StatusServiceUnavailable)
			return
		}
		ev := messages.CampaignCreated{
			CampaignID: id, SegmentJSON: req.Segment, Channels: req.Channels,
			Priority: normalizePriority(req.Priority),
		}
		if err := d.Publisher.Publish(ctx, ev); err != nil {
			// Row persisted but publish failed: report 202 so the caller can retry-publish;
			// a reconciliation sweep (fast-follow) can re-emit pending campaigns.
			obs.Logger().Error("publish: emit failed", "campaign", id, "err", err)
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(map[string]any{"campaign_id": id, "warning": "created, publish pending"})
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]int64{"campaign_id": id})
	}
}

func getHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			http.Error(w, "bad id", http.StatusBadRequest)
			return
		}
		c, err := d.Store.Get(r.Context(), id)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"campaign_id": c.ID, "status": c.Status})
	}
}

func normalizePriority(p messages.Priority) messages.Priority {
	if p == messages.PriorityHigh {
		return messages.PriorityHigh
	}
	return messages.PriorityNormal
}

func clientIP(r *http.Request) string {
	for i := len(r.RemoteAddr) - 1; i >= 0; i-- {
		if r.RemoteAddr[i] == ':' {
			return r.RemoteAddr[:i]
		}
	}
	return r.RemoteAddr
}
