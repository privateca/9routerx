package providers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCodexCLIVersionDefaultsToPin(t *testing.T) {
	codexVersion.reset()
	t.Cleanup(codexVersion.reset)
	t.Setenv("CODEX_CLIENT_VERSION_AUTO", "false")
	t.Setenv("CODEX_CLIENT_VERSION", "")
	if got := CodexCLIVersion(); got != CodexCLIVersionDefault {
		t.Fatalf("CodexCLIVersion() = %q, want pin %q", got, CodexCLIVersionDefault)
	}
}

func TestCodexCLIVersionEnvWinsOverCache(t *testing.T) {
	codexVersion.reset()
	t.Cleanup(codexVersion.reset)
	t.Setenv("CODEX_CLIENT_VERSION_AUTO", "true")
	t.Setenv("CODEX_CLIENT_VERSION", "9.9.9")
	codexVersion.mu.Lock()
	codexVersion.version = "0.180.0"
	codexVersion.mu.Unlock()
	if got := codexCLIVersion(false); got != "9.9.9" {
		t.Fatalf("CodexCLIVersion() = %q, want env 9.9.9", got)
	}
}

func TestCodexCLIVersionRefreshIsLastGoodWins(t *testing.T) {
	codexVersion.reset()
	t.Cleanup(codexVersion.reset)
	t.Setenv("CODEX_CLIENT_VERSION", "")
	t.Setenv("CODEX_CLIENT_VERSION_AUTO", "true")
	serve := func(version string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":"` + version + `"}`))
		}))
	}
	good := serve("0.178.0")
	defer good.Close()
	codexVersion.refresh(context.Background(), good.URL)
	if got := codexCLIVersion(false); got != "0.178.0" {
		t.Fatalf("after good refresh = %q, want 0.178.0", got)
	}
	stale := serve("0.1.0")
	defer stale.Close()
	codexVersion.refresh(context.Background(), stale.URL)
	if got := codexCLIVersion(false); got != "0.178.0" {
		t.Fatalf("after stale refresh = %q, want last good 0.178.0", got)
	}
}

func TestCodexVersionEndpoint(t *testing.T) {
	if got := codexVersionEndpoint(""); got != "https://registry.npmjs.org/@openai%2Fcodex/latest" {
		t.Errorf("default endpoint = %q", got)
	}
	if got := codexVersionEndpoint("http://127.0.0.1:1234"); got != "http://127.0.0.1:1234/@openai%2Fcodex/latest" {
		t.Errorf("registry root = %q", got)
	}
	if got := codexVersionEndpoint("http://127.0.0.1:1234/custom/latest"); got != "http://127.0.0.1:1234/custom/latest" {
		t.Errorf("complete endpoint = %q", got)
	}
}

func TestCodexVersionComparison(t *testing.T) {
	if !codexVersionHigher("0.177.10", "0.177.9") {
		t.Error("0.177.10 should sort above 0.177.9")
	}
	if codexVersionHigher("0.177.4", "0.177.4") {
		t.Error("equal versions must not count as higher")
	}
	if codexVersionHigher("0.177.4", "0.178.0") {
		t.Error("lower version must not count as higher")
	}
	for _, version := range []string{"0.177.4", "1.2.3"} {
		if !codexVersionValid(version) {
			t.Errorf("%q should be valid", version)
		}
	}
	for _, version := range []string{"", "1.2", "1.2.3-beta", "v1.2.3"} {
		if codexVersionValid(version) {
			t.Errorf("%q should be invalid", version)
		}
	}
}
