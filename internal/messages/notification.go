package messages

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// NID returns the deterministic notification id "campaignID:userID:channel".
func (m ChannelMessage) NID() string {
	return fmt.Sprintf("%d:%d:%s", m.CampaignID, m.UserID, m.Channel)
}

func UnmarshalChannel(b []byte) (ChannelMessage, error) {
	var m ChannelMessage
	err := json.Unmarshal(b, &m)
	return m, err
}

func ParseNID(nid string) (campaignID, userID int64, channel string, err error) {
	parts := strings.SplitN(nid, ":", 3)
	if len(parts) != 3 {
		return 0, 0, "", fmt.Errorf("malformed nid %q", nid)
	}
	if campaignID, err = strconv.ParseInt(parts[0], 10, 64); err != nil {
		return 0, 0, "", err
	}
	if userID, err = strconv.ParseInt(parts[1], 10, 64); err != nil {
		return 0, 0, "", err
	}
	return campaignID, userID, parts[2], nil
}

const (
	EventSent      = "sent"
	EventDelivered = "delivered"
	EventOpened    = "opened"
	EventClicked   = "clicked"
	EventFailed    = "failed"
)

type NotificationEvent struct {
	NID        string    `json:"nid"`
	CampaignID int64     `json:"campaign_id"`
	UserID     int64     `json:"user_id"`
	Channel    string    `json:"channel"`
	Type       string    `json:"type"`
	Reason     string    `json:"reason,omitempty"`
	TS         time.Time `json:"ts"`
}

func (m ChannelMessage) Event(typ, reason string) NotificationEvent {
	return NotificationEvent{
		NID: m.NID(), CampaignID: m.CampaignID, UserID: m.UserID,
		Channel: m.Channel, Type: typ, Reason: reason, TS: time.Now(),
	}
}

func (e NotificationEvent) Marshal() ([]byte, error) { return json.Marshal(e) }

func UnmarshalEvent(b []byte) (NotificationEvent, error) {
	var e NotificationEvent
	err := json.Unmarshal(b, &e)
	return e, err
}
