package deliver

import (
	"context"
	"encoding/json"
	"fmt"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/zeeshan/abc-notify/internal/messages"
)

type WebPush struct{ pub, priv, subject string }

func NewWebPush(pub, priv, subject string) *WebPush {
	return &WebPush{pub: pub, priv: priv, subject: subject}
}

func (*WebPush) Channel() string { return "push" }

func classifyPush(status int) error {
	switch {
	case status >= 200 && status < 300:
		return nil
	case status == 404 || status == 410:
		return &Permanent{Reason: "expired"}
	default:
		return fmt.Errorf("web push status %d", status)
	}
}

func (w *WebPush) Send(ctx context.Context, m messages.ChannelMessage) error {
	var sub webpush.Subscription
	if err := json.Unmarshal([]byte(m.Token), &sub); err != nil {
		return &Permanent{Reason: "bad_subscription", Err: err}
	}
	body, _ := json.Marshal(map[string]string{"title": m.Payload.Title, "body": m.Payload.Body})
	resp, err := webpush.SendNotificationWithContext(ctx, body, &sub, &webpush.Options{
		Subscriber: w.subject, VAPIDPublicKey: w.pub, VAPIDPrivateKey: w.priv, TTL: 60,
	})
	if err != nil {
		return err // transient (network)
	}
	defer resp.Body.Close()
	return classifyPush(resp.StatusCode)
}
