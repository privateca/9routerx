// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	json "encoding/json/v2"
	"fmt"
	"testing"
)

func TestSanitizeNIMBodyDropsRejectedParams(t *testing.T) {
	for _, param := range nimRejectedParams {
		t.Run(param, func(t *testing.T) {
			in := fmt.Sprintf(`{"model":"m","%s":"x","messages":[{"role":"user","content":"hi"}]}`, param)
			out := sanitizeNIMBody([]byte(in))
			var body map[string]any
			if err := json.Unmarshal(out, &body); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if _, has := body[param]; has {
				t.Errorf("%s survived sanitisation: %s", param, out)
			}
			if body["model"] != "m" {
				t.Errorf("sanitiser dropped an unrelated field: %s", out)
			}
		})
	}
}

func TestSanitizeNIMBodyDropsMinimaxThinking(t *testing.T) {
	in := `{"model":"minimax-m2","thinking":{"type":"enabled"},"messages":[]}`
	out := sanitizeNIMBody([]byte(in))
	var body map[string]any
	if err := json.Unmarshal(out, &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, has := body["thinking"]; has {
		t.Errorf("minimax thinking survived: %s", out)
	}
}

func TestSanitizeNIMBodyKeepsThinkingForOtherModels(t *testing.T) {
	in := `{"model":"glm-5","thinking":{"type":"enabled"},"messages":[]}`
	out := sanitizeNIMBody([]byte(in))
	var body map[string]any
	if err := json.Unmarshal(out, &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, has := body["thinking"]; !has {
		t.Errorf("glm thinking was dropped: %s", out)
	}
}

func TestSanitizeNIMBodyCoercesNumericSchemaStrings(t *testing.T) {
	in := `{"model":"m","tools":[{"type":"function","function":{"name":"f","parameters":{"type":"object","properties":{"n":{"type":"array","maxItems":"12","minimum":"0.5"}}}}}]}`
	out := sanitizeNIMBody([]byte(in))
	var body map[string]any
	if err := json.Unmarshal(out, &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	tools := body["tools"].([]any)
	fn := tools[0].(map[string]any)["function"].(map[string]any)
	props := fn["parameters"].(map[string]any)["properties"].(map[string]any)
	n := props["n"].(map[string]any)
	if n["maxItems"] != float64(12) {
		t.Errorf("maxItems = %#v, want 12", n["maxItems"])
	}
	if n["minimum"] != 0.5 {
		t.Errorf("minimum = %#v, want 0.5", n["minimum"])
	}
}

func TestSanitizeNIMBodyCleanRequestIsByteIdentical(t *testing.T) {
	in := []byte(`{"model":"m","messages":[{"role":"user","content":"hi"}]}`)
	if out := sanitizeNIMBody(in); string(out) != string(in) {
		t.Errorf("clean body was re-serialised:\n got %s\nwant %s", out, in)
	}
}
