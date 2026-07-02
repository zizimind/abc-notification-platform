// Package runtimex holds small process-lifecycle helpers shared by every
// service main: a signal-aware context and graceful HTTP serving. Centralizing
// them keeps shutdown behaviour consistent (clean SIGTERM handling under
// docker/k8s) instead of each main ignoring ListenAndServe errors.
package runtimex

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/zeeshan/abc-notify/internal/obs"
)

// SignalContext returns a context cancelled on SIGINT/SIGTERM. Long-running
// consumers pass it to their Run loop so they stop cleanly on shutdown.
func SignalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

// ServeHTTP runs an HTTP server that shuts down gracefully when ctx is cancelled
// (e.g. on SIGTERM). It blocks until the server stops and returns any error
// other than the expected http.ErrServerClosed.
func ServeHTTP(ctx context.Context, name, addr string, h http.Handler) error {
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second}

	errCh := make(chan error, 1)
	go func() {
		obs.Logger().Info(name+" listening", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		obs.Logger().Info(name + " shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
