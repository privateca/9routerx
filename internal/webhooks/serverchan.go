// 9RouterX — source port and modifications by https://github.com/yanstd888/
package webhooks

import (
	"context"
	"fmt"
	"net/url"
)

// serverChanTarget pushes to Server酱. The configured URL is the send endpoint
// with the SendKey in its path (https://sctapi.ftqq.com/SCT….send); the message
// itself travels as query parameters, the shape the service documents.
type serverChanTarget struct {
	url string
}

func (t serverChanTarget) Type() string  { return TargetServerChan }
func (t serverChanTarget) Enabled() bool { return t.url != "" }

const (
	maxServerChanTitle = 32
	maxServerChanDesp  = 32 * 1024
)

func (t serverChanTarget) Send(event Event) error {
	if t.url == "" {
		return fmt.Errorf("webhooks: serverchan: url is empty")
	}
	u, err := url.Parse(t.url)
	if err != nil {
		return fmt.Errorf("webhooks: serverchan: parse url: %w", err)
	}
	q := u.Query()
	q.Set("title", clip(event.Title, maxServerChanTitle))
	q.Set("desp", clip(pushText(event), maxServerChanDesp))
	u.RawQuery = q.Encode()
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	return postRaw(ctx, defaultClient, u.String(), "", nil)
}
