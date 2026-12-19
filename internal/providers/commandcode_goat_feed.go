package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	commandcodeGoatFeedDefaultURL     = "https://api.commandcode.ai/provider/v1/models"
	commandcodeGoatFeedDefaultRefresh = 6 * time.Hour
)

var commandcodeGoatFeedClient = &http.Client{Timeout: 10 * time.Second}
var commandcodeGoatFeed = &commandcodeGoatFeedState{}

type commandcodeGoatSnapshot struct {
	models  []string
	formats map[string]ModelFormats
	windows map[string]int
}

type commandcodeGoatFeedState struct {
	lifecycle     sync.Mutex
	mu            sync.RWMutex
	endpoint      string
	connectionURL string
	started       bool
	snapshot      *commandcodeGoatSnapshot
	cancel        context.CancelFunc
	done          chan struct{}
	wake          chan struct{}
	fetchCancel   context.CancelFunc
}

type commandcodeGoatFeedPayload struct {
	Data []commandcodeGoatFeedModel `json:"data"`
}

type commandcodeGoatFeedModel struct {
	ID                 string   `json:"id"`
	ContextLength      int      `json:"context_length"`
	SupportedEndpoints []string `json:"supported_endpoints"`
}

// ConfigureCommandcodeGoatFeed starts the optional background model refresh.
// COMMANDCODE_GOAT_FEED_AUTO defaults to true; false/0/no/off disables it.
// COMMANDCODE_GOAT_FEED_URL overrides the saved connection URL.
// Readers return the last valid snapshot and never wait for a network request.
func ConfigureCommandcodeGoatFeed(url string) {
	commandcodeGoatFeed.configure(url, true)
}

// configure takes the saved connection URL. The process-wide feed keeps the
// first non-empty URL; explicit clears (a saved empty value) release it. Lazy
// calls from lookups pass explicit=false so they never erase a saved URL.
func (state *commandcodeGoatFeedState) configure(connectionURL string, explicit bool) {
	if !commandcodeGoatFeedAutoEnabled() {
		return
	}
	state.lifecycle.Lock()
	defer state.lifecycle.Unlock()
	endpoint := strings.TrimSpace(os.Getenv("COMMANDCODE_GOAT_FEED_URL"))
	saved := strings.TrimSpace(connectionURL)
	if saved != "" {
		if state.connectionURL == "" {
			state.connectionURL = saved
		}
	} else if explicit {
		state.connectionURL = ""
	}
	if endpoint == "" {
		endpoint = state.connectionURL
	}
	if endpoint == "" {
		endpoint = commandcodeGoatFeedDefaultURL
	}
	state.mu.Lock()
	endpointChanged := state.endpoint != endpoint
	state.endpoint = endpoint
	if endpointChanged && state.fetchCancel != nil {
		state.fetchCancel()
	}
	state.mu.Unlock()
	if state.cancel != nil {
		if endpointChanged {
			// Wake the existing worker without waiting for its canceled request.
			select {
			case state.wake <- struct{}{}:
			default:
			}
		}
		return
	}
	state.startLocked(commandcodeGoatFeedRefreshInterval())
}

// startLocked launches the single refresh worker while lifecycle is held.
func (state *commandcodeGoatFeedState) startLocked(interval time.Duration) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	state.cancel, state.done = cancel, done
	state.wake = make(chan struct{}, 1)
	state.mu.Lock()
	state.started = true
	state.mu.Unlock()
	go state.run(ctx, interval, done)
}

func (state *commandcodeGoatFeedState) run(ctx context.Context, interval time.Duration, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	state.refresh(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-state.wake:
			if commandcodeGoatFeedAutoEnabled() {
				state.refresh(ctx)
			}
		case <-ticker.C:
			if commandcodeGoatFeedAutoEnabled() {
				state.refresh(ctx)
			}
		}
	}
}

func (state *commandcodeGoatFeedState) refresh(ctx context.Context) {
	state.mu.Lock()
	endpoint := state.endpoint
	fetchCtx, cancel := context.WithCancel(ctx)
	state.fetchCancel = cancel
	state.mu.Unlock()
	defer state.finishFetch(cancel)
	req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "9RouterX-commandcode-goat-catalog/1.0")
	response, err := commandcodeGoatFeedClient.Do(req)
	if err != nil {
		return
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 4*1024*1024+1))
	if err != nil || len(body) > 4*1024*1024 {
		return
	}
	var payload commandcodeGoatFeedPayload
	if json.Unmarshal(body, &payload) != nil {
		return
	}
	snapshot, ok := newCommandcodeGoatFeedSnapshot(payload.Data)
	if !ok {
		return
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.endpoint != endpoint {
		return
	}
	state.snapshot = snapshot
}

func (state *commandcodeGoatFeedState) finishFetch(cancel context.CancelFunc) {
	cancel()
	state.mu.Lock()
	defer state.mu.Unlock()
	state.fetchCancel = nil
}

func newCommandcodeGoatFeedSnapshot(rows []commandcodeGoatFeedModel) (*commandcodeGoatSnapshot, bool) {
	if len(rows) == 0 {
		return nil, false
	}
	snapshot := &commandcodeGoatSnapshot{
		models:  make([]string, 0, len(rows)),
		formats: make(map[string]ModelFormats, len(rows)),
		windows: make(map[string]int, len(rows)),
	}
	for _, row := range rows {
		id := strings.TrimSpace(row.ID)
		if id == "" || row.ContextLength <= 0 || len(row.SupportedEndpoints) == 0 {
			return nil, false
		}
		if _, exists := snapshot.formats[id]; exists {
			return nil, false
		}
		formats, ok := commandcodeGoatEndpointFormats(row.SupportedEndpoints)
		if !ok {
			return nil, false
		}
		snapshot.models = append(snapshot.models, id)
		snapshot.formats[id] = formats
		snapshot.windows[id] = row.ContextLength
	}
	return snapshot, true
}

func commandcodeGoatEndpointFormats(endpoints []string) (ModelFormats, bool) {
	formats := make([]string, 0, len(endpoints))
	for _, endpoint := range endpoints {
		var format string
		switch endpoint {
		case "/chat/completions":
			format = FormatOpenAI
		case "/responses":
			format = FormatOpenAIResponses
		case "/messages":
			format = FormatClaude
		default:
			return ModelFormats{}, false
		}
		if !slices.Contains(formats, format) {
			formats = append(formats, format)
		}
	}
	target := formats[0]
	if slices.Contains(formats, FormatOpenAI) {
		target = FormatOpenAI
	}
	return ModelFormats{TargetFormat: target, SupportedFormats: formats}, true
}

func commandcodeGoatCurrentSnapshot() *commandcodeGoatSnapshot {
	if !commandcodeGoatFeedAutoEnabled() {
		return nil
	}
	commandcodeGoatFeed.mu.RLock()
	started := commandcodeGoatFeed.started
	commandcodeGoatFeed.mu.RUnlock()
	if !started {
		commandcodeGoatFeed.configure("", false)
	}
	commandcodeGoatFeed.mu.RLock()
	defer commandcodeGoatFeed.mu.RUnlock()
	return commandcodeGoatFeed.snapshot
}

func commandcodeGoatFeedAutoEnabled() bool {
	return commandCodeAutoEnabled("COMMANDCODE_GOAT_FEED_AUTO")
}

func commandcodeGoatFeedRefreshInterval() time.Duration {
	interval, err := time.ParseDuration(strings.TrimSpace(os.Getenv("COMMANDCODE_GOAT_FEED_REFRESH")))
	if err == nil && interval > 0 {
		return interval
	}
	return commandcodeGoatFeedDefaultRefresh
}

func resetCommandcodeGoatFeed() {
	commandcodeGoatFeed.reset()
}

func (state *commandcodeGoatFeedState) reset() {
	state.lifecycle.Lock()
	defer state.lifecycle.Unlock()
	if state.cancel != nil {
		state.cancel()
		<-state.done
	}
	state.cancel, state.done = nil, nil
	state.wake = nil
	state.mu.Lock()
	defer state.mu.Unlock()
	state.endpoint = ""
	state.connectionURL = ""
	state.started = false
	state.snapshot = nil
}
