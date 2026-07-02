package runtimex

import (
	"net/http"
	"net/http/pprof"
	"runtime"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/zeeshan/abc-notify/internal/obs"
)

// StartDebug starts a background diagnostics server exposing Go pprof profiles
// and Prometheus metrics, when addr is non-empty (e.g. ":6060"). It is safe on
// every service — including the non-HTTP workers — giving a uniform endpoint for
// heap/CPU/goroutine profiling (`go tool pprof`) and metrics scraping.
//
// It is intended for development/staging; leave DEBUG_ADDR unset in production or
// keep the port on a private network.
func StartDebug(addr string) {
	if addr == "" {
		return
	}
	// Sample block and mutex contention so those profiles are populated.
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)

	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile) // CPU
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })

	go func() {
		obs.Logger().Info("debug server (pprof + metrics)", "addr", addr)
		srv := &http.Server{Addr: addr, Handler: mux}
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			obs.Logger().Error("debug server stopped", "err", err)
		}
	}()
}
