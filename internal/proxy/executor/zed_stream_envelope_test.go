// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"strings"
	"testing"
)

// Zed wraps its provider chunks in {"event":...} and reports lifecycle in
// {"status":...}. Both shapes must be unwrapped before the bridges see them.
func TestZedJSONLToSSEUnwrapsEnvelopes(t *testing.T) {
	input := strings.Join([]string{
		`{"event":{"type":"message_start","message":{"id":"msg_1"}}}`,
		`{"status":{"type":"failed","message":"boom"}}`,
		`{"status":"stream_ended"}`,
	}, "\n")
	out := string(readAllFramed([]byte(input)))

	if !strings.Contains(out, `data: {"type":"message_start"`) {
		t.Errorf("event envelope was not unwrapped:\n%s", out)
	}
	if strings.Contains(out, `"event":`) {
		t.Errorf("event envelope leaked through:\n%s", out)
	}
	if !strings.Contains(out, `[Zed error] boom`) {
		t.Errorf("failed status did not become an error chunk:\n%s", out)
	}
	if !strings.Contains(out, "data: [DONE]") {
		t.Errorf("stream_ended did not terminate the stream:\n%s", out)
	}
}
