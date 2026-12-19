package providers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func goatFeedTestState(t *testing.T) {
	t.Helper()
	resetCommandcodeGoatFeed()
	t.Cleanup(resetCommandcodeGoatFeed)
	t.Setenv("COMMANDCODE_GOAT_FEED_AUTO", "true")
	t.Setenv("COMMANDCODE_GOAT_FEED_REFRESH", "5ms")
}

func waitGoatFeed(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for !condition() {
		select {
		case <-deadline.C:
			t.Fatal("timed out waiting for catalog refresh")
		case <-tick.C:
		}
	}
}

func TestCommandcodeGoatEndpointFormatsChoosesSupportedTarget(t *testing.T) {
	tests := []struct {
		name      string
		endpoints []string
		want      string
	}{
		{"chat preferred", []string{"/responses", "/chat/completions"}, FormatOpenAI},
		{"responses only", []string{"/responses"}, FormatOpenAIResponses},
		{"messages and responses", []string{"/messages", "/responses"}, FormatClaude},
		{"messages only", []string{"/messages"}, FormatClaude},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formats, ok := commandcodeGoatEndpointFormats(tt.endpoints)
			if !ok {
				t.Fatalf("endpoints %v rejected", tt.endpoints)
			}
			if formats.TargetFormat != tt.want {
				t.Errorf("target = %s, want %s", formats.TargetFormat, tt.want)
			}
			if !slices.Contains(formats.SupportedFormats, formats.TargetFormat) {
				t.Errorf("target %s is not supported by %v", formats.TargetFormat, formats.SupportedFormats)
			}
		})
	}
	if _, ok := commandcodeGoatEndpointFormats([]string{"/unknown"}); ok {
		t.Error("unknown endpoint accepted")
	}
}

func TestCommandcodeGoatSnapshotDecember(t *testing.T) {
	if len(commandcodeGoatModels) != 115 {
		t.Fatalf("snapshot has %d models, want 115", len(commandcodeGoatModels))
	}
	if slices.Contains(commandcodeGoatModels, "stepfun/Step-5-Preview") {
		t.Fatal("removed model remains in snapshot")
	}
	tests := []struct {
		name    string
		formats []string
		window  int
	}{
		{"gpt-6.3-astra", []string{FormatOpenAI, FormatOpenAIResponses}, 1050000},
		{"amazon/ergo-1.0", []string{FormatOpenAI, FormatOpenAIResponses, FormatClaude}, 1048576},
		{"minimax/minimax-m4", []string{FormatOpenAI}, 1000000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mf, ok := commandcodeGoatModelFormats[tt.name]
			if !ok || mf.TargetFormat != FormatOpenAI || !reflect.DeepEqual(mf.SupportedFormats, tt.formats) {
				t.Errorf("formats = %+v, want %v", mf, tt.formats)
			}
			if got := commandcodeGoatContextWindows[tt.name]; got != tt.window {
				t.Errorf("context = %d, want %d", got, tt.window)
			}
		})
	}
	counts := map[int]int{}
	for _, id := range commandcodeGoatModels {
		counts[len(commandcodeGoatModelFormats[id].SupportedFormats)]++
	}
	if !reflect.DeepEqual(counts, map[int]int{1: 30, 2: 81, 3: 4}) {
		t.Errorf("lane counts = %v", counts)
	}
}

func TestCommandcodeGoatFeedRefresh(t *testing.T) {
	goatFeedTestState(t)
	var mode atomic.Int32
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("User-Agent") == "" || r.Header.Get("Accept") != "application/json" {
			t.Error("missing catalog request headers")
		}
		switch mode.Load() {
		case 1:
			w.WriteHeader(http.StatusInternalServerError)
		case 2:
			fmt.Fprint(w, "{")
		case 3:
			fmt.Fprint(w, `{"data":[]}`)
		default:
			fmt.Fprint(w, `{"data":[{"id":"test-live/messages","context_length":321000,"supported_endpoints":["/messages"]},{"id":"zai-org/GLM-5.3","context_length":765432,"supported_endpoints":["/chat/completions","/messages"]}]}`)
		}
	}))
	defer srv.Close()
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", srv.URL+"/models")
	_ = GetCapabilitiesDetailForModel("commandcode-goat", "zai-org/GLM-5.3")
	CommandcodeGoatModels()
	waitGoatFeed(t, func() bool { return slices.Contains(CommandcodeGoatModels(), "test-live/messages") })
	if got := CommandcodeGoatTarget("test-live/messages"); got != FormatClaude {
		t.Errorf("live target = %q", got)
	}
	if got := commandCodeGoatCapabilities("test-live/messages").ContextWindow; got != 321000 {
		t.Errorf("live window = %d", got)
	}
	if got := commandCodeGoatCapabilities("zai-org/GLM-5.3").ContextWindow; got != 765432 {
		t.Errorf("updated static window = %d", got)
	}
	if got := GetCapabilitiesDetailForModel("commandcode-goat", "zai-org/GLM-5.3").ContextWindow; got != 765432 {
		t.Errorf("cached capability window = %d", got)
	}
	mf, ok := GetModelFormats("cmc-goat", "test-live/messages")
	if !ok || !reflect.DeepEqual(mf.SupportedFormats, []string{FormatClaude}) {
		t.Fatalf("live formats = %+v, %v", mf, ok)
	}
	if !slices.Contains(GetProviderModels("commandcode-goat"), "test-live/messages") {
		t.Error("provider picker did not get live models")
	}
	models := CommandcodeGoatModels()
	models[0] = "mutated"
	mf.SupportedFormats[0] = "mutated"
	if CommandcodeGoatModels()[0] == "mutated" {
		t.Error("catalog exposed mutable models")
	}
	again, _ := GetModelFormats("cmc-goat", "test-live/messages")
	if again.SupportedFormats[0] == "mutated" {
		t.Error("catalog exposed mutable formats")
	}
	if got := CommandcodeGoatTarget("claude-opus-5-5"); got != FormatClaude {
		t.Error("missing live row lost static fallback")
	}
	for _, state := range []int32{1, 2, 3} {
		mode.Store(state)
		before := calls.Load()
		waitGoatFeed(t, func() bool { return calls.Load() > before+1 })
		if CommandcodeGoatModels()[0] != "test-live/messages" {
			t.Fatalf("failure mode %d replaced last valid catalog", state)
		}
	}
}

func TestCommandcodeGoatFeedNonblocking(t *testing.T) {
	goatFeedTestState(t)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
		fmt.Fprint(w, `{"data":[]}`)
	}))
	defer srv.Close()
	defer close(release)
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", srv.URL)
	returned := make(chan struct{})
	go func() { CommandcodeGoatModels(); close(returned) }()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("lookup waited for network")
	}
}

func TestCommandcodeGoatFeedDisabled(t *testing.T) {
	goatFeedTestState(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer srv.Close()
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", srv.URL)
	for _, value := range []string{"false", "0", "no", "off"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("COMMANDCODE_GOAT_FEED_AUTO", value)
			ConfigureCommandcodeGoatFeed(srv.URL)
			if got := CommandcodeGoatModels(); !reflect.DeepEqual(got, commandcodeGoatModels) {
				t.Error("disabled feed changed snapshot")
			}
			if calls.Load() != 0 {
				t.Error("disabled feed fetched")
			}
		})
	}
}

func TestCommandcodeGoatFeedFirstConnection(t *testing.T) {
	goatFeedTestState(t)
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", "")
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"first-connection","context_length":123,"supported_endpoints":["/chat/completions"]}]}`)
	}))
	defer first.Close()
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"second-connection","context_length":123,"supported_endpoints":["/chat/completions"]}]}`)
	}))
	defer second.Close()
	ConfigureCommandcodeGoatFeed(first.URL)
	ConfigureCommandcodeGoatFeed(second.URL)
	waitGoatFeed(t, func() bool { return slices.Contains(CommandcodeGoatModels(), "first-connection") })
	if slices.Contains(CommandcodeGoatModels(), "second-connection") {
		t.Fatal("replaced the first connection URL")
	}
}

func TestCommandcodeGoatFeedClearsSavedURL(t *testing.T) {
	goatFeedTestState(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"env-feed","context_length":123,"supported_endpoints":["/chat/completions"]}]}`)
	}))
	defer srv.Close()
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", srv.URL)
	ConfigureCommandcodeGoatFeed("http://127.0.0.1:1/saved")
	commandcodeGoatFeed.configure("", false)
	if got := savedCommandcodeGoatFeedURL(); got != "http://127.0.0.1:1/saved" {
		t.Fatalf("lazy configure cleared the saved URL: %q", got)
	}
	ConfigureCommandcodeGoatFeed("")
	if got := savedCommandcodeGoatFeedURL(); got != "" {
		t.Fatalf("explicit clear kept the saved URL: %q", got)
	}
}

func savedCommandcodeGoatFeedURL() string {
	commandcodeGoatFeed.lifecycle.Lock()
	defer commandcodeGoatFeed.lifecycle.Unlock()
	return commandcodeGoatFeed.connectionURL
}

func TestCommandcodeGoatFeedConcurrentReaders(t *testing.T) {
	goatFeedTestState(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"race-test","context_length":999,"supported_endpoints":["/messages"]}]}`)
	}))
	defer srv.Close()
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", srv.URL)
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			for range 500 {
				CommandcodeGoatModels()
				CommandcodeGoatTarget("race-test")
				GetModelFormats("cmc-goat", "race-test")
				commandCodeGoatCapabilities("race-test")
			}
		})
	}
	wg.Wait()
	waitGoatFeed(t, func() bool { return slices.Contains(CommandcodeGoatModels(), "race-test") })
}
