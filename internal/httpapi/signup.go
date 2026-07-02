package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/store"
	"golang.org/x/crypto/bcrypt"
)

type signupReq struct {
	Email       string   `json:"email"`
	Password    string   `json:"password"`
	Country     string   `json:"country"`
	Locale      string   `json:"locale"`
	AppVersion  string   `json:"app_version"`
	Products    []string `json:"products"`
	DeviceToken string   `json:"device_token"`
}

func clientIP(r *http.Request) string {
	host := r.RemoteAddr
	for j := len(host) - 1; j >= 0; j-- {
		if host[j] == ':' {
			return host[:j]
		}
	}
	return host
}

func signupHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ok, retry, err := d.Limiter.Allow(ctx, "rl:signup:"+clientIP(r), 5, time.Minute)
		if err != nil {
			http.Error(w, "rate limiter error", http.StatusServiceUnavailable)
			return
		}
		if !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		var req signupReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Password == "" {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
		if err != nil {
			http.Error(w, "hash error", http.StatusInternalServerError)
			return
		}
		id, err := d.Store.CreateUser(ctx, store.CreateUserInput{
			Email: req.Email, PasswordHash: string(hash), Country: req.Country,
			Locale: req.Locale, AppVersion: req.AppVersion, Products: req.Products,
			DeviceToken: req.DeviceToken,
		})
		if err != nil {
			http.Error(w, "conflict", http.StatusConflict)
			return
		}
		obs.Logger().Info("signup", "user_id", id, "country", req.Country)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]int64{"user_id": id})
	}
}
