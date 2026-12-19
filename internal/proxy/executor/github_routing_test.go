// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import "testing"

func TestCopilotResponsesModelSlug(t *testing.T) {
	tests := []struct {
		model string
		want  bool
	}{
		{"gpt-6.1", true},
		{"github/gpt-6.1", true},
		{"gpt-5.5", true},
		{"gpt-5.6-codex(high)", true},
		{"gpt-5.4", false},
		{"gpt-5", false},
		{"gpt-6", false},
		{"claude-sonnet-4.5", false},
	}
	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			if got := IsCopilotResponsesModelSlug(tt.model); got != tt.want {
				t.Errorf("IsCopilotResponsesModelSlug(%q) = %v, want %v", tt.model, got, tt.want)
			}
		})
	}
}

func TestIsClaudeModel(t *testing.T) {
	for _, model := range []string{"claude-sonnet-4.5", "github/claude-3-7-sonnet", "CLAUDE-opus-4"} {
		if !isClaudeModel(model) {
			t.Errorf("isClaudeModel(%q) = false, want true", model)
		}
	}
	for _, model := range []string{"gpt-6.1", "gemini-2.5-pro"} {
		if isClaudeModel(model) {
			t.Errorf("isClaudeModel(%q) = true, want false", model)
		}
	}
}
