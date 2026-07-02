// Package welcome turns each signup into a one-off welcome notification, reusing
// the broadcast pipeline via a persistent high-priority template campaign.
package welcome

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/events"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/resolver"
)

const welcomeProduct = "account"

// EnsureCampaign returns the welcome template campaign id, creating it once if
// absent. Idempotent: safe to call on every service start.
func EnsureCampaign(ctx context.Context, st *campaign.Store) (int64, error) {
	if id, ok, err := st.FindByProduct(ctx, welcomeProduct); err != nil {
		return 0, err
	} else if ok {
		return id, nil
	}
	id, err := st.Create(ctx, campaign.CreateInput{
		Product:     welcomeProduct,
		Title:       "Welcome to ABC 🎉",
		SegmentJSON: json.RawMessage(`{"field":"product","op":"has","value":"__welcome__"}`),
		Channels:    []string{"push", "email", "live"},
		Priority:    messages.PriorityHigh,
	})
	if err != nil {
		return 0, fmt.Errorf("welcome: ensure campaign: %w", err)
	}
	return id, nil
}

// HandleSignup emits a single-user notification for a user.created event. Other
// event types (e.g. prefs updates) are ignored. Pure aside from the sink call.
func HandleSignup(ctx context.Context, welcomeID int64, raw []byte, sink resolver.BatchSink) error {
	e, err := events.Unmarshal(raw)
	if err != nil {
		return fmt.Errorf("welcome: decode event: %w", err)
	}
	if e.Type != events.EventUserCreated {
		return nil
	}
	return sink.Send(ctx, messages.NotificationBatch{CampaignID: welcomeID, UserIDs: []int64{e.UserID}})
}
