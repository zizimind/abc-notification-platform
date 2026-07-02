package deliver

import (
	"context"
	"fmt"
	"net/smtp"
	"net/url"

	"github.com/zeeshan/abc-notify/internal/messages"
)

type Email struct{ addr, from, baseURL string }

func NewEmail(addr, from, baseURL string) *Email {
	return &Email{addr: addr, from: from, baseURL: baseURL}
}

func (*Email) Channel() string { return "email" }

func renderEmail(nid, baseURL string, p messages.Payload) string {
	// nid is "campaign:user:channel" — colons are valid unescaped in a query value,
	// and the Events API reads it back via Query().Get. Only the click destination
	// (arbitrary URL) needs escaping.
	click := fmt.Sprintf("%s/v1/events/click?nid=%s&url=%s",
		baseURL, nid, url.QueryEscape("https://www.abc.net.au/iview"))
	pixel := fmt.Sprintf("%s/v1/events/pixel?nid=%s", baseURL, nid)
	return fmt.Sprintf(
		`<html><body><h2>%s</h2><p>%s</p><p><a href="%s">Watch now</a></p><img src="%s" width="1" height="1" alt=""></body></html>`,
		p.Title, p.Body, click, pixel)
}

func (e *Email) Send(ctx context.Context, m messages.ChannelMessage) error {
	to := fmt.Sprintf("user%d@demo.abc", m.UserID)
	html := renderEmail(m.NID(), e.baseURL, m.Payload)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		e.from, to, m.Payload.Title, html)
	return smtp.SendMail(e.addr, nil, e.from, []string{to}, []byte(msg))
}
