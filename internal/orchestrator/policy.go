// Package orchestrator applies per-user delivery policy and fans out to channels.
package orchestrator

import "github.com/zeeshan/abc-notify/internal/messages"

// Decision is the outcome of the policy pipeline for one user.
type Decision int

const (
	Deliver Decision = iota
	Defer
	SuppressDuplicate
	SuppressNoChannel
	SuppressFreqCap
)

// UserState is the hydrated per-user context the decision depends on. Keeping the
// decision logic pure (state in, decision out) makes every branch unit-testable.
type UserState struct {
	Channels         []string // user's preferred channels
	QuietHoursActive bool
	WakeUnix         int64 // epoch when quiet hours end; used only when deferring
	FreqCount        int   // sends already made in the rolling window
	FreqCap          int   // user's cap; <=0 means unlimited
	DedupHit         bool
}

// Decide runs the ordered pipeline: dedup -> channel intersection -> quiet hours
// (bypassed by high priority) -> frequency cap. It returns the decision and, when
// delivering or deferring, the eligible channel intersection.
func Decide(campaignChannels []string, priority messages.Priority, s UserState) (Decision, []string) {
	if s.DedupHit {
		return SuppressDuplicate, nil
	}
	eligible := intersect(campaignChannels, s.Channels)
	if len(eligible) == 0 {
		return SuppressNoChannel, nil
	}
	if s.QuietHoursActive && priority != messages.PriorityHigh {
		return Defer, eligible
	}
	if s.FreqCap > 0 && s.FreqCount >= s.FreqCap {
		return SuppressFreqCap, nil
	}
	return Deliver, eligible
}

// intersect returns elements of `first` that also appear in `second`, preserving
// the order of `first`. Generic over any comparable element type so it is reusable
// beyond channel strings and needs no per-type duplication.
func intersect[T comparable](first, second []T) []T {
	if len(first) == 0 || len(second) == 0 {
		return nil
	}
	set := make(map[T]struct{}, len(second))
	for _, v := range second {
		set[v] = struct{}{}
	}
	out := make([]T, 0, len(first))
	for _, v := range first {
		if _, ok := set[v]; ok {
			out = append(out, v)
		}
	}
	return out
}
