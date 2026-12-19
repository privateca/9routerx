// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package tokensaver

import (
	"strings"
	"testing"
)

// System-prompt injection re-marshals the whole body, so a plain
// map[string]any decode rounds integers above 2^53 through float64 and
// silently rewrites fields the injector never touched. Every injection
// variant must preserve the original numeric literal.
func TestInjectSystemPromptVariants_PreserveLargeIntegers(t *testing.T) {
	const largeID = "9007199254740993" // 2^53 + 1, not representable in float64
	chatBody := []byte(`{"model":"gpt-4o","large_id":` + largeID + `,"messages":[{"role":"user","content":"hi"}]}`)
	claudeBody := []byte(`{"model":"claude","large_id":` + largeID + `,"system":"be nice","messages":[{"role":"user","content":"hi"}]}`)

	tests := []struct {
		name   string
		inject func() ([]byte, bool)
	}{
		{
			name:   "chat",
			inject: func() ([]byte, bool) { return InjectSystemPrompt(chatBody, "be terse") },
		},
		{
			name:   "claude",
			inject: func() ([]byte, bool) { return InjectSystemPromptClaude(claudeBody, "be terse") },
		},
		{
			name:   "prefix",
			inject: func() ([]byte, bool) { return InjectPrefixSystemPrompt(chatBody, "be terse", false) },
		},
		{
			name:   "suffix",
			inject: func() ([]byte, bool) { return InjectSuffixSystemPrompt(chatBody, "be terse", false) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, changed := tt.inject()
			if !changed {
				t.Fatalf("expected injection to apply, body: %s", out)
			}
			if !strings.Contains(string(out), largeID) {
				t.Errorf("large integer corrupted: want %s preserved, body: %s", largeID, out)
			}
		})
	}
}

// A JSON null body decodes to a nil map; writing the system field into it
// panics. Injection must fail open: body untouched, false.
func TestInjectSystemPromptVariants_NullBodyFailsOpen(t *testing.T) {
	body := []byte("null")

	tests := []struct {
		name   string
		inject func() ([]byte, bool)
	}{
		{
			name:   "chat",
			inject: func() ([]byte, bool) { return InjectSystemPrompt(body, "be terse") },
		},
		{
			name:   "claude",
			inject: func() ([]byte, bool) { return InjectSystemPromptClaude(body, "be terse") },
		},
		{
			name:   "prefix claude native",
			inject: func() ([]byte, bool) { return InjectPrefixSystemPrompt(body, "be terse", true) },
		},
		{
			name:   "suffix claude native",
			inject: func() ([]byte, bool) { return InjectSuffixSystemPrompt(body, "be terse", true) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, changed := tt.inject()
			if changed {
				t.Errorf("expected no change on null body, got: %s", out)
			}
			if string(out) != "null" {
				t.Errorf("expected body returned untouched, got: %s", out)
			}
		})
	}
}
