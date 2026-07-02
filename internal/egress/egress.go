package egress

import (
	"context"
	"time"

	"github.com/zeeshan/abc-notify/internal/ratelimit"
)

// Shaper paces outbound sends to at most qps per second using the slice #1
// token bucket. Wait blocks until a token is available so a channel worker
// never overruns its provider; the unsent backlog stays durably in Kafka.
type Shaper struct {
	lim *ratelimit.Limiter
	key string
	qps int
}

func NewShaper(lim *ratelimit.Limiter, channel string, qps int) *Shaper {
	return &Shaper{lim: lim, key: "egress:" + channel, qps: qps}
}

func (s *Shaper) Wait(ctx context.Context) error {
	for {
		ok, retry, err := s.lim.Allow(ctx, s.key, s.qps, time.Second)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if retry <= 0 || retry > 100*time.Millisecond {
			retry = 100 * time.Millisecond // cap poll interval
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retry):
		}
	}
}
