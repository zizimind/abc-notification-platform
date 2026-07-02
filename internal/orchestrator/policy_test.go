package orchestrator

import (
	"reflect"
	"testing"

	"github.com/zeeshan/abc-notify/internal/messages"
)

func TestDecide(t *testing.T) {
	t.Parallel()
	camp := []string{"push", "email"}
	tests := []struct {
		name         string
		priority     messages.Priority
		state        UserState
		want         Decision
		wantEligible []string
	}{
		{"dedup hit wins first", messages.PriorityNormal, UserState{DedupHit: true, Channels: []string{"push"}}, SuppressDuplicate, nil},
		{"no channel overlap", messages.PriorityNormal, UserState{Channels: []string{"sms"}}, SuppressNoChannel, nil},
		{"quiet hours defers", messages.PriorityNormal, UserState{Channels: []string{"push"}, QuietHoursActive: true}, Defer, []string{"push"}},
		{"high priority bypasses quiet hours", messages.PriorityHigh, UserState{Channels: []string{"push"}, QuietHoursActive: true, FreqCap: 5}, Deliver, []string{"push"}},
		{"over freq cap suppressed", messages.PriorityNormal, UserState{Channels: []string{"push"}, FreqCount: 5, FreqCap: 5}, SuppressFreqCap, nil},
		{"happy path delivers intersection", messages.PriorityNormal, UserState{Channels: []string{"push", "sms"}, FreqCount: 0, FreqCap: 5}, Deliver, []string{"push"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, eligible := Decide(camp, tc.priority, tc.state)
			if got != tc.want {
				t.Fatalf("decision = %v, want %v", got, tc.want)
			}
			if tc.wantEligible != nil && !reflect.DeepEqual(eligible, tc.wantEligible) {
				t.Fatalf("eligible = %v, want %v", eligible, tc.wantEligible)
			}
		})
	}
}
