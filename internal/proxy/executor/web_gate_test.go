// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestWebExecutorsEnabledResolution pins the three-source gate: an explicit
// env wins two ways (true forces on, false is the kill-switch), and with no
// env the stored setting decides.
func TestWebExecutorsEnabledResolution(t *testing.T) {
	prev := webExecutorsGloballyEnabled.Load()
	t.Cleanup(func() { SetWebExecutorsEnabled(prev) })

	for _, tt := range []struct {
		name    string
		env     string
		setting bool
		want    bool
	}{
		{"unset/off", "", false, false},
		{"unset/on", "", true, true},
		{"true/off", "true", false, true},
		{"true/on", "true", true, true},
		{"1/off", "1", false, true},
		{"false/on", "false", true, false},
		{"false/off", "false", false, false},
		{"0/on", "0", true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ENABLE_WEB_EXECUTORS", tt.env)
			SetWebExecutorsEnabled(tt.setting)
			if got := WebExecutorsEnabled(); got != tt.want {
				t.Fatalf("WebExecutorsEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSeedWebExecutorsFromEnvOnlyWhenExplicit pins the startup order fix: the
// restored dashboard setting must survive a restart when the env is unset,
// while an explicit env still seeds (and can kill) the gate.
func TestSeedWebExecutorsFromEnvOnlyWhenExplicit(t *testing.T) {
	prev := webExecutorsGloballyEnabled.Load()
	t.Cleanup(func() { SetWebExecutorsEnabled(prev) })

	t.Setenv("ENABLE_WEB_EXECUTORS", "")
	SetWebExecutorsEnabled(true)
	SeedWebExecutorsFromEnv(false)
	if !WebExecutorsEnabled() {
		t.Fatal("an unset env must not overwrite the restored setting")
	}

	t.Setenv("ENABLE_WEB_EXECUTORS", "false")
	SeedWebExecutorsFromEnv(false)
	if WebExecutorsEnabled() {
		t.Fatal("an explicit false must seed the kill-switch")
	}

	t.Setenv("ENABLE_WEB_EXECUTORS", "true")
	SeedWebExecutorsFromEnv(true)
	if !WebExecutorsEnabled() {
		t.Fatal("an explicit true must seed the gate on")
	}
}

// TestWebExecutorDisabledMessages pins all three 403 copies: each names the
// dashboard toggle and the env escape hatch.
func TestWebExecutorDisabledMessages(t *testing.T) {
	prev := webExecutorsGloballyEnabled.Load()
	t.Cleanup(func() { SetWebExecutorsEnabled(prev) })
	t.Setenv("ENABLE_WEB_EXECUTORS", "")
	SetWebExecutorsEnabled(false)

	assertBoth := func(t *testing.T, msg string) {
		t.Helper()
		for _, want := range []string{
			"enable Web Executors globally in the dashboard",
			"ENABLE_WEB_EXECUTORS=true",
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("message %q missing %q", msg, want)
			}
		}
	}

	rec := httptest.NewRecorder()
	if CheckWebExecutorAllowed(rec, "deepseek-web") {
		t.Fatal("gate should be closed")
	}
	assertBoth(t, rec.Body.String())

	if _, err := GenerateGrokMedia(context.Background(), nil, "", "prompt", "image", "", 0, 1); err == nil {
		t.Fatal("grok media should be refused")
	} else {
		assertBoth(t, err.Error())
	}

	if _, err := GenerateMusatMedia(context.Background(), nil, "", "prompt", "image", "", 0, "", 1); err == nil {
		t.Fatal("musat media should be refused")
	} else {
		assertBoth(t, err.Error())
	}
}

// TestProviderSwitchesStayIndependentOfWebExecutorGate pins that the legacy
// musat/claude switches keep their own semantics under the new global gate.
func TestProviderSwitchesStayIndependentOfWebExecutorGate(t *testing.T) {
	prevMusat, prevClaude := MusatWebEnabled(), ClaudeWebEnabled()
	t.Cleanup(func() {
		SetMusatWebEnabled(prevMusat)
		SetClaudeWebEnabled(prevClaude)
	})
	t.Setenv("ENABLE_WEB_EXECUTORS", "false")
	t.Setenv("MUSE_WEB_ENABLED", "")
	t.Setenv("CLAUDE_WEB_ENABLED", "")
	SetMusatWebEnabled(true)
	SetClaudeWebEnabled(true)
	if !MusatWebEnabled() || !ClaudeWebEnabled() {
		t.Fatal("per-provider switches must not be gated by ENABLE_WEB_EXECUTORS")
	}
}
