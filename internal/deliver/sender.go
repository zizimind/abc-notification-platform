package deliver

import (
	"context"
	"errors"

	"github.com/zeeshan/abc-notify/internal/messages"
)

// Sender delivers a single channel message to its provider/transport.
type Sender interface {
	Channel() string
	Send(ctx context.Context, m messages.ChannelMessage) error
}

// Permanent marks a non-retryable failure (e.g. expired push subscription,
// offline live-feed user). The worker records failed{Reason} and does not retry.
type Permanent struct {
	Reason string
	Err    error
}

func (e *Permanent) Error() string {
	if e.Err != nil {
		return e.Reason + ": " + e.Err.Error()
	}
	return e.Reason
}

func AsPermanent(err error) (*Permanent, bool) {
	var p *Permanent
	if errors.As(err, &p) {
		return p, true
	}
	return nil, false
}
