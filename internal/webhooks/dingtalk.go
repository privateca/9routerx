// 9RouterX — source port and modifications by https://github.com/yanstd888/
package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// dingTalkTarget pushes to a DingTalk robot. The configured URL is the robot
// webhook with its access_token in the query; a robot that also uses the
// signed (加签) mode carries its secret there too, and the secret is taken out
// of the URL before the request is signed.
type dingTalkTarget struct {
	url string
}

func (t dingTalkTarget) Type() string  { return TargetDingTalk }
func (t dingTalkTarget) Enabled() bool { return t.url != "" }

const maxDingTalkContent = 4096

// dingTalkMessage is the robot's text body: msgtype picks the shape, text
// carries the content.
type dingTalkMessage struct {
	MsgType string `json:"msgtype"`
	Text    struct {
		Content string `json:"content"`
	} `json:"text"`
}

func (t dingTalkTarget) Send(event Event) error {
	if t.url == "" {
		return fmt.Errorf("webhooks: dingtalk: url is empty")
	}
	dest, err := dingTalkSignedURL(t.url, time.Now())
	if err != nil {
		return err
	}
	msg := dingTalkMessage{MsgType: "text"}
	msg.Text.Content = clip(pushText(event), maxDingTalkContent)
	return postMessage(dest, msg)
}

// dingTalkSignedURL adds timestamp and sign to a robot URL that carries a
// secret, as DingTalk's signed mode requires: base64(HMAC-SHA256(secret,
// timestamp+"\n"+secret)).
func dingTalkSignedURL(raw string, now time.Time) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("webhooks: dingtalk: parse url: %w", err)
	}
	q := u.Query()
	secret := q.Get("secret")
	if secret == "" {
		return u.String(), nil
	}
	q.Del("secret")
	ts := strconv.FormatInt(now.UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "\n" + secret))
	q.Set("timestamp", ts)
	q.Set("sign", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	u.RawQuery = q.Encode()
	return u.String(), nil
}
