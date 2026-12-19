package providers

import (
	"testing"
	"time"
)

// A connection resolve must not join a worker still unwinding its request.
func TestCommandcodeGoatFeedConfigureDoesNotJoinWorker(t *testing.T) {
	t.Setenv("COMMANDCODE_GOAT_FEED_AUTO", "true")
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", "")
	done := make(chan struct{})
	state := &commandcodeGoatFeedState{
		endpoint: "http://127.0.0.1:1/old",
		cancel:   func() {},
		done:     done,
		started:  true,
	}
	returned := make(chan struct{})
	go func() {
		state.configure("http://127.0.0.1:1/new", true)
		close(returned)
	}()
	select {
	case <-returned:
		close(done)
	case <-time.After(time.Second):
		close(done)
		<-returned
		state.lifecycle.Lock()
		if state.cancel != nil {
			state.cancel()
			<-state.done
		}
		state.lifecycle.Unlock()
		t.Fatal("connection resolve waited for the previous worker")
	}
}

func TestCommandcodeGoatFeedConfigureKeepsFirstSavedURL(t *testing.T) {
	t.Setenv("COMMANDCODE_GOAT_FEED_AUTO", "true")
	t.Setenv("COMMANDCODE_GOAT_FEED_URL", "")
	state := &commandcodeGoatFeedState{
		endpoint:      "http://127.0.0.1:1/old",
		connectionURL: "http://127.0.0.1:1/old",
		cancel:        func() {},
		done:          make(chan struct{}),
		started:       true,
	}
	state.configure("http://127.0.0.1:1/new", true)
	if state.endpoint != "http://127.0.0.1:1/old" || state.connectionURL != "http://127.0.0.1:1/old" {
		t.Fatalf("endpoint = %q, connection URL = %q", state.endpoint, state.connectionURL)
	}
	close(state.done)
}
