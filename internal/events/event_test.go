package events

import "testing"

func TestRoundTrip(t *testing.T) {
	e := UserEvent{
		Type: EventUserCreated, UserID: 42, Country: "AU", Locale: "en-AU",
		AppVersion: "4.2.0", Products: []string{"iview", "news"},
		FrequencyCap: 5, DeviceTokens: []string{"tok1"},
	}
	b, err := e.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Unmarshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != 42 || got.Country != "AU" || len(got.Products) != 2 {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}
