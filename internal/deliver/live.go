package deliver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/sse"
)

type Live struct{ hub *sse.Hub }

func NewLive(hub *sse.Hub) *Live { return &Live{hub: hub} }

func (*Live) Channel() string { return "live" }

func (l *Live) Send(_ context.Context, m messages.ChannelMessage) error {
	b, _ := json.Marshal(m.Payload)
	if n := l.hub.Publish(fmt.Sprintf("user:%d", m.UserID), b); n == 0 {
		return &Permanent{Reason: "offline"}
	}
	return nil
}
