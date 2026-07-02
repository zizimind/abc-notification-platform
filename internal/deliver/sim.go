package deliver

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/zeeshan/abc-notify/internal/messages"
)

// Sim is a stand-in for a real provider client (FCM/APNs/Twilio). It consumes
// and shapes for real but does not call any paid provider. Swapping in a real
// client is a one-type change behind the Sender interface.
type Sim struct {
	channel  string
	failRate float64
	mu       sync.Mutex
	rng      *rand.Rand
}

func NewSim(channel string, failRate float64) *Sim {
	return &Sim{channel: channel, failRate: failRate, rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

func (s *Sim) Channel() string { return s.channel }

func (s *Sim) Send(_ context.Context, _ messages.ChannelMessage) error {
	s.mu.Lock()
	r := s.rng.Float64()
	s.mu.Unlock()
	time.Sleep(time.Millisecond) // simulate provider latency
	if r < s.failRate {
		return fmt.Errorf("simulated %s provider failure", s.channel)
	}
	return nil
}
