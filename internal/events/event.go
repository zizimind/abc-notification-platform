package events

import "encoding/json"

const (
	EventUserCreated  = "user.created"
	EventPrefsUpdated = "user.prefs_updated"
)

type UserEvent struct {
	Type         string   `json:"type"`
	UserID       int64    `json:"user_id"`
	Country      string   `json:"country"`
	Locale       string   `json:"locale"`
	AppVersion   string   `json:"app_version"`
	Products     []string `json:"products"`
	FrequencyCap int      `json:"frequency_cap"`
	DeviceTokens []string `json:"device_tokens"`
	LastActiveAt string   `json:"last_active_at"`
}

func (e UserEvent) Marshal() ([]byte, error) { return json.Marshal(e) }

func Unmarshal(b []byte) (UserEvent, error) {
	var e UserEvent
	err := json.Unmarshal(b, &e)
	return e, err
}
