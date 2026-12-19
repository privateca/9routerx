package providers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	testCommandCodeOverride  = "1.99.9"
	testCommandCodePublished = "1.97.4"
	testCommandCodeLower     = "0.9.0"
)

func TestCommandCodeCLIVersionEnvironment(t *testing.T) {
	t.Setenv("COMMAND_CODE_VERSION_AUTO", "false")
	tests := []struct{ name, value, want string }{
		{"floor", "", CommandCodeCLIVersionDefault},
		{"override", testCommandCodeOverride, testCommandCodeOverride},
		{"trimmed", " " + testCommandCodeOverride + " ", testCommandCodeOverride},
		{"lower explicit override", testCommandCodeLower, testCommandCodeLower},
		{"leading zeroes", "01.099.009", "01.099.009"},
		{"reject prerelease", testCommandCodeOverride + "-beta", CommandCodeCLIVersionDefault},
		{"reject missing segment", "1.99", CommandCodeCLIVersionDefault},
		{"reject unicode digits", "１.99.9", CommandCodeCLIVersionDefault},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("COMMAND_CODE_VERSION", tt.value)
			if got := CommandCodeCLIVersion(); got != tt.want {
				t.Errorf("version = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCommandCodeCLIVersionOverrideStartsAutoRefresh(t *testing.T) {
	var fetches atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches.Add(1)
		_, _ = io.WriteString(w, fmt.Sprintf(`{"version":%q}`, testCommandCodePublished))
	}))
	defer server.Close()
	t.Setenv("COMMAND_CODE_VERSION", testCommandCodeOverride)
	t.Setenv("COMMAND_CODE_VERSION_AUTO", "true")
	t.Setenv("COMMAND_CODE_NPM_REGISTRY", server.URL)
	resetCommandCodeVersionForTest(t)
	if got := CommandCodeCLIVersion(); got != testCommandCodeOverride {
		t.Fatalf("override = %q, want %s", got, testCommandCodeOverride)
	}
	waitCommandCodeCondition(t, func() bool { return fetches.Load() > 0 })
	if got := CommandCodeCLIVersion(); got != testCommandCodeOverride {
		t.Errorf("override after refresh = %q, want %s", got, testCommandCodeOverride)
	}
}

func TestCommandCodeCLIVersionRefresh(t *testing.T) {
	var response atomic.Value
	response.Store(fmt.Sprintf(`{"version":%q}`, testCommandCodePublished))
	var status atomic.Int32
	status.Store(http.StatusOK)
	var fetches atomic.Int32
	var gate atomic.Bool
	gate.Store(true)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/command-code/latest" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Error("missing JSON accept header")
		}
		if gate.Load() {
			<-release
		}
		w.WriteHeader(int(status.Load()))
		_, _ = io.WriteString(w, response.Load().(string))
	}))
	defer server.Close()
	t.Setenv("COMMAND_CODE_VERSION", "")
	t.Setenv("COMMAND_CODE_VERSION_AUTO", "true")
	t.Setenv("COMMAND_CODE_NPM_REGISTRY", server.URL)
	t.Setenv("COMMAND_CODE_VERSION_REFRESH", "10ms")
	resetCommandCodeVersionForTest(t)
	if got := CommandCodeCLIVersion(); got != CommandCodeCLIVersionDefault {
		t.Errorf("initial version = %q", got)
	}
	gate.Store(false)
	close(release)
	waitCommandCodeVersion(t, testCommandCodePublished)
	bodies := []string{
		fmt.Sprintf(`{"version":%q}`, testCommandCodeLower),
		fmt.Sprintf(`{"version":%q}`, "garbage"),
		`not json`,
		fmt.Sprintf(`{"version":%q}`, CommandCodeCLIVersionDefault),
	}
	for _, body := range bodies {
		response.Store(body)
		before := fetches.Load()
		waitCommandCodeCondition(t, func() bool { return fetches.Load() > before })
		if got := CommandCodeCLIVersion(); got != testCommandCodePublished {
			t.Errorf("after rejected response: version = %q", got)
		}
	}
	status.Store(http.StatusInternalServerError)
	before := fetches.Load()
	waitCommandCodeCondition(t, func() bool { return fetches.Load() > before })
	if got := CommandCodeCLIVersion(); got != testCommandCodePublished {
		t.Errorf("after 500: version = %q", got)
	}
	t.Setenv("COMMAND_CODE_VERSION", testCommandCodeOverride)
	if got := CommandCodeCLIVersion(); got != testCommandCodeOverride {
		t.Errorf("live override = %q", got)
	}
	t.Setenv("COMMAND_CODE_VERSION", "invalid")
	if got := CommandCodeCLIVersion(); got != testCommandCodePublished {
		t.Errorf("invalid override fallback = %q", got)
	}
}

func TestCommandCodeCLIVersionBackgroundAndConcurrent(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() { close(started) })
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		_, _ = io.WriteString(w, fmt.Sprintf(`{"version":%q}`, testCommandCodePublished))
	}))
	defer server.Close()
	t.Setenv("COMMAND_CODE_VERSION", "")
	t.Setenv("COMMAND_CODE_VERSION_AUTO", "true")
	t.Setenv("COMMAND_CODE_NPM_REGISTRY", server.URL+"/command-code/latest")
	t.Setenv("COMMAND_CODE_VERSION_REFRESH", "10ms")
	resetCommandCodeVersionForTest(t)
	got := make(chan string, 1)
	go func() { got <- CommandCodeCLIVersion() }()
	select {
	case version := <-got:
		if version != CommandCodeCLIVersionDefault {
			t.Errorf("initial = %q", version)
		}
	case <-time.After(time.Second):
		t.Fatal("lookup blocked on network")
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("no background fetch")
	}
	var group sync.WaitGroup
	for i := 0; i < 32; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for j := 0; j < 100; j++ {
				_ = CommandCodeCLIVersion()
			}
		}()
	}
	close(release)
	group.Wait()
	waitCommandCodeVersion(t, testCommandCodePublished)
}

func TestCommandCodeCLIVersionAutoOffAndRejectedVersions(t *testing.T) {
	var fetches atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches.Add(1)
		_, _ = io.WriteString(w, fmt.Sprintf(`{"version":%q}`, testCommandCodeLower))
	}))
	defer server.Close()
	t.Setenv("COMMAND_CODE_VERSION", "")
	t.Setenv("COMMAND_CODE_NPM_REGISTRY", server.URL)
	for _, value := range []string{"false", "0", "no", "off", " OFF "} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("COMMAND_CODE_VERSION_AUTO", value)
			resetCommandCodeVersionForTest(t)
			if got := CommandCodeCLIVersion(); got != CommandCodeCLIVersionDefault {
				t.Errorf("version = %q", got)
			}
			if fetches.Load() != 0 {
				t.Error("auto-off fetched registry")
			}
		})
	}
	t.Setenv("COMMAND_CODE_VERSION_AUTO", "true")
	t.Setenv("COMMAND_CODE_VERSION_REFRESH", "10ms")
	resetCommandCodeVersionForTest(t)
	_ = CommandCodeCLIVersion()
	waitCommandCodeCondition(t, func() bool { return fetches.Load() > 0 })
	if got := CommandCodeCLIVersion(); got != CommandCodeCLIVersionDefault {
		t.Errorf("lower registry version = %q", got)
	}
}

func TestCommandCodeVersionComparison(t *testing.T) {
	tests := []struct {
		name, value, floor string
		higher             bool
	}{
		{"patch", "1.96.1", CommandCodeCLIVersionDefault, true},
		{"minor numeric", "1.100.0", "1.99.9", true},
		{"major numeric", "10.0.0", "2.99.9", true},
		{"leading zeroes equal", "01.096.000", CommandCodeCLIVersionDefault, false},
		{"unbounded numeric", "999999999999999999999999.0.0", CommandCodeCLIVersionDefault, true},
		{"lower", "0.9.0", CommandCodeCLIVersionDefault, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := commandCodeVersionHigher(tt.value, tt.floor); got != tt.higher {
				t.Errorf("higher = %v, want %v", got, tt.higher)
			}
		})
	}
}

func resetCommandCodeVersionForTest(t *testing.T) {
	t.Helper()
	commandCodeVersion.reset()
	t.Cleanup(commandCodeVersion.reset)
}

func waitCommandCodeVersion(t *testing.T, want string) {
	t.Helper()
	waitCommandCodeCondition(t, func() bool { return CommandCodeCLIVersion() == want })
}

func waitCommandCodeCondition(t *testing.T, condition func() bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for !condition() {
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatal("background refresh did not finish")
		}
	}
}
