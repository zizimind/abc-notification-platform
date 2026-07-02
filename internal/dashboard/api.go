package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/go-chi/chi/v5"
	"github.com/zeeshan/abc-notify/internal/obs"
)

type Funnel struct {
	Sent      uint64 `json:"sent"`
	Delivered uint64 `json:"delivered"`
	Opened    uint64 `json:"opened"`
	Clicked   uint64 `json:"clicked"`
}

// Query counts distinct nids per stage (uniqExactIf) so at-least-once event
// redelivery never inflates the funnel.
func Query(ctx context.Context, conn driver.Conn, campaignID int64) (Funnel, error) {
	var f Funnel
	err := conn.QueryRow(ctx, `
		SELECT
		  uniqExactIf(nid, type='sent'),
		  uniqExactIf(nid, type='delivered'),
		  uniqExactIf(nid, type='opened'),
		  uniqExactIf(nid, type='clicked')
		FROM notification_events WHERE campaign_id = ?`, campaignID).
		Scan(&f.Sent, &f.Delivered, &f.Opened, &f.Clicked)
	return f, err
}

func NewServer(conn driver.Conn) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Handle("/metrics", obs.MetricsHandler())
	r.Get("/v1/dashboard/stream", func(w http.ResponseWriter, req *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		cid, _ := strconv.ParseInt(req.URL.Query().Get("campaign_id"), 10, 64)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			f, err := Query(req.Context(), conn, cid)
			if err == nil {
				b, _ := json.Marshal(f)
				fmt.Fprintf(w, "data: %s\n\n", b)
				flusher.Flush()
			}
			select {
			case <-req.Context().Done():
				return
			case <-ticker.C:
			}
		}
	})
	return r
}
