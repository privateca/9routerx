// 9RouterX — source port and modifications by https://github.com/yanstd888/
package webhooks

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// pushoverTarget pushes to a Pushover application. The configured URL is the
// Pushover message endpoint with the application token and the user key in
// its query (https://api.pushover.net/1/messages.json?token=…&user=…): one
// URL column carries all a destination needs, like every other adapter.
type pushoverTarget struct {
	url string
}

func (t pushoverTarget) Type() string  { return TargetPushover }
func (t pushoverTarget) Enabled() bool { return t.url != "" }

const (
	maxPushoverTitle   = 250
	maxPushoverMessage = 1024
)

func (t pushoverTarget) Send(event Event) error {
	if t.url == "" {
		return fmt.Errorf("webhooks: pushover: url is empty")
	}
	u, err := url.Parse(t.url)
	if err != nil {
		return fmt.Errorf("webhooks: pushover: parse url: %w", err)
	}
	q := u.Query()
	token, user := q.Get("token"), q.Get("user")
	if token == "" || user == "" {
		return fmt.Errorf("webhooks: pushover: url needs token and user query parameters")
	}
	q.Del("token")
	q.Del("user")
	u.RawQuery = q.Encode()
	form := url.Values{
		"token":   {token},
		"user":    {user},
		"title":   {clip(event.Title, maxPushoverTitle)},
		"message": {clip(pushText(event), maxPushoverMessage)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	return postRaw(ctx, defaultClient, u.String(), "application/x-www-form-urlencoded", []byte(form.Encode()))
}

// pushText is the message body: the title line and the detail under it.
func pushText(event Event) string {
	if event.Body == "" {
		return event.Title
	}
	return event.Title + "\n" + event.Body
}

// clip truncates s to at most n bytes: a push service that rejects an
// over-long message would make the channel silently dead.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "")
}
