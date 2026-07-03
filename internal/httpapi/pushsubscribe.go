package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/store"
)

// Notifier delivers a channel message directly (used by the demo "test push"
// endpoint to bypass audience resolution and notify a single user).
type Notifier interface {
	Publish(ctx context.Context, topic string, msg messages.ChannelMessage) error
}

type subscribeReq struct {
	UserID       int64           `json:"user_id"`
	Subscription json.RawMessage `json:"subscription"`
}

func pushSubscribeHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req subscribeReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == 0 || len(req.Subscription) == 0 {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		sub := string(req.Subscription)
		if err := d.Store.UpsertPushSubscription(ctx, req.UserID, sub); err != nil {
			http.Error(w, "store error", http.StatusInternalServerError)
			return
		}
		// Append the subscription to the user's cached token set (dedup on endpoint upstream).
		d.Redis.SAdd(ctx, fmt.Sprintf("user:%d:tokens", req.UserID), sub)
		obs.Logger().Info("push subscribed", "user_id", req.UserID)
		w.WriteHeader(http.StatusNoContent)
	}
}

func vapidPublicKeyHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"key": d.VAPIDPublic})
	}
}

// pushTestHandler sends a single real Web Push to the given user by reading their
// stored subscription and producing a notif.push message directly — bypassing
// audience resolution so the demo user reliably sees an OS notification.
func pushTestHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Notifier == nil {
			http.Error(w, "notifier not configured", http.StatusServiceUnavailable)
			return
		}
		var req struct {
			UserID int64 `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == 0 {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		sub, err := d.Store.GetPushSubscription(ctx, req.UserID)
		if errors.Is(err, store.ErrNoSubscription) {
			http.Error(w, "enable push first", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, "store error", http.StatusInternalServerError)
			return
		}
		msg := messages.ChannelMessage{
			UserID: req.UserID, Channel: "push", Token: sub,
			Payload: messages.Payload{Title: "ABC Notify ✅", Product: "account", Body: "Your notifications are working!"},
		}
		if err := d.Notifier.Publish(ctx, "notif.push", msg); err != nil {
			http.Error(w, "publish failed", http.StatusServiceUnavailable)
			return
		}
		obs.Logger().Info("test push sent", "user_id", req.UserID)
		w.WriteHeader(http.StatusAccepted)
	}
}
