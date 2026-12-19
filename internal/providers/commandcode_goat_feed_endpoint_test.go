package providers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestCommandcodeGoatFeedEndpointChangeRestartsRefresh(t *testing.T) {
	t.Setenv("COMMANDCODE_GOAT_FEED_AUTO", "true")
	t.Setenv("COMMANDCODE_GOAT_FEED_REFRESH", "1h")
	oldStarted := make(chan struct{})
	oldRelease := make(chan struct{})
	var releaseOnce sync.Once
	releaseOld := func() { releaseOnce.Do(func() { close(oldRelease) }) }
	oldServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(oldStarted)
		<-oldRelease
		fmt.Fprint(w, `{"data":[{"id":"stale-endpoint","context_length":111,"supported_endpoints":["/chat/completions"]}]}`)
	}))
	defer oldServer.Close()
	defer releaseOld()
	newServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"configured-endpoint","context_length":222,"supported_endpoints":["/messages"]}]}`)
	}))
	defer newServer.Close()

	state := &commandcodeGoatFeedState{}
	t.Cleanup(state.reset)
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", oldServer.URL)
	state.configure("", true)
	select {
	case <-oldStarted:
	case <-time.After(time.Second):
		t.Fatal("initial feed request did not start")
	}

	t.Setenv("COMMANDCODE_GOAT_FEED_URL", "")
	state.configure(newServer.URL, true)
	releaseOld()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		state.mu.RLock()
		loaded := state.snapshot != nil && slices.Contains(state.snapshot.models, "configured-endpoint")
		stale := state.snapshot != nil && slices.Contains(state.snapshot.models, "stale-endpoint")
		state.mu.RUnlock()
		if loaded {
			return
		}
		if stale {
			t.Fatal("response from the previous endpoint replaced the configured feed")
		}
		select {
		case <-deadline.C:
			t.Fatal("configured endpoint did not refresh promptly")
		case <-ticker.C:
		}
	}
}
