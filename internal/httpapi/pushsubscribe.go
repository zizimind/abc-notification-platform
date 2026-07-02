package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/zeeshan/abc-notify/internal/obs"
)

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
