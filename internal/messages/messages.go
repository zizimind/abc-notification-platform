// Package messages defines the Kafka payload contracts exchanged between the
// publish, resolver, and orchestrator services. Keeping them in one place makes
// the wire format a single source of truth.
package messages

import (
	"encoding/json"
	"errors"
	"fmt"
)

// MaxBatchIDs bounds how many user IDs a single notifications message carries.
const MaxBatchIDs = 1000

// Priority controls whether quiet hours are honored.
type Priority string

const (
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
)

// CampaignCreated is emitted by the Push API once a campaign row is persisted.
type CampaignCreated struct {
	CampaignID  int64           `json:"campaign_id"`
	SegmentJSON json.RawMessage `json:"segment_json"`
	Channels    []string        `json:"channels"`
	Priority    Priority        `json:"priority"`
}

// NotificationBatch is a chunk of resolved user IDs for one campaign.
type NotificationBatch struct {
	CampaignID int64   `json:"campaign_id"`
	UserIDs    []int64 `json:"user_ids"`
}

// Validate guards the batch-size invariant before it is produced to Kafka.
func (b NotificationBatch) Validate() error {
	if b.CampaignID == 0 {
		return errors.New("messages: batch missing campaign_id")
	}
	if len(b.UserIDs) > MaxBatchIDs {
		return fmt.Errorf("messages: batch has %d ids, max %d", len(b.UserIDs), MaxBatchIDs)
	}
	return nil
}

// Payload is the user-visible notification content.
type Payload struct {
	Title   string `json:"title"`
	Product string `json:"product"`
	Body    string `json:"body"`
}

// ChannelMessage is the per-channel fan-out unit consumed by slice #3 workers.
type ChannelMessage struct {
	CampaignID int64   `json:"campaign_id"`
	UserID     int64   `json:"user_id"`
	Channel    string  `json:"channel"`
	Token      string  `json:"token"`
	Payload    Payload `json:"payload"`
}
