// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"testing"

	json "encoding/json/v2"
)

func TestNormalizeChatGPTPlanBody(t *testing.T) {
	body := []byte(`{
		"model": "gpt-6",
		"store": true,
		"stream": false,
		"temperature": 0.2,
		"max_tokens": 32,
		"top_p": 0.9,
		"metadata": {"trace": "x"},
		"safety_identifier": "user-1",
		"_internal": true,
		"max_output_tokens": 64,
		"previous_response_id": "resp_1",
		"input": [
			{"type": "message", "role": "system", "content": "be terse"},
			{"type": "message", "role": "user", "content": "hi"}
		],
		"tools": [
			{"type": "function", "name": "shell"},
			{"type": "web_search"},
			{"type": "namespace", "name": "ns", "tools": [
				{"type": "function", "name": "nested"},
				{"type": "web_search_preview"}
			]}
		]
	}`)
	out, err := normalizeChatGPTPlanBody(body)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got["store"] != false || got["stream"] != true {
		t.Fatalf("store/stream = %v/%v, want false/true", got["store"], got["stream"])
	}
	for _, field := range []string{"temperature", "max_tokens", "top_p", "metadata", "safety_identifier", "_internal", "max_output_tokens", "previous_response_id"} {
		if _, ok := got[field]; ok {
			t.Errorf("%s was not omitted", field)
		}
	}

	input := got["input"].([]any)
	if len(input) != 3 {
		t.Fatalf("input length = %d, want 3", len(input))
	}
	additional := input[0].(map[string]any)
	if additional["type"] != "additional_tools" || additional["role"] != "developer" {
		t.Errorf("first input = %v, want additional_tools/developer", additional)
	}
	if tools := additional["tools"].([]any); len(tools) != 1 || tools[0].(map[string]any)["name"] != "shell" {
		t.Errorf("additional tools = %v, want only shell", additional["tools"])
	}
	if role := input[1].(map[string]any)["role"]; role != "developer" {
		t.Errorf("system role = %v, want developer", role)
	}

	tools := got["tools"].([]any)
	if len(tools) != 2 {
		t.Fatalf("tools length = %d, want 2 (web_search + namespace)", len(tools))
	}
	if tools[0].(map[string]any)["type"] != "web_search" {
		t.Errorf("tools[0] = %v, want web_search", tools[0])
	}
	namespace := tools[1].(map[string]any)
	nested := namespace["tools"].([]any)
	if len(nested) != 2 {
		t.Fatalf("namespace tools length = %d, want 2", len(nested))
	}
	if nested[1].(map[string]any)["type"] != "web_search_preview" {
		t.Errorf("namespace kept %v, want the function and web_search_preview", nested)
	}
}

func TestNormalizeChatGPTPlanBodyStringInput(t *testing.T) {
	out, err := normalizeChatGPTPlanBody([]byte(`{"input": "hello"}`))
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	input := got["input"].([]any)
	if len(input) != 1 {
		t.Fatalf("input length = %d, want 1", len(input))
	}
	msg := input[0].(map[string]any)
	if msg["role"] != "user" || msg["content"] != "hello" {
		t.Errorf("input = %v, want user/hello", msg)
	}
}

func TestNormalizeChatGPTPlanBodyRejectsUnsupportedTool(t *testing.T) {
	for name, body := range map[string]string{
		"top level": `{"input": [], "tools": [{"type": "mcp"}]}`,
		"nested":    `{"input": [], "tools": [{"type": "namespace", "tools": [{"type": "mcp"}]}]}`,
		"no nested": `{"input": [], "tools": [{"type": "namespace"}]}`,
	} {
		if _, err := normalizeChatGPTPlanBody([]byte(body)); err == nil {
			t.Errorf("%s: unsupported tool was accepted", name)
		}
	}
}
