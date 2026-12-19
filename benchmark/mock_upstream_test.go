// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestMockCountsModelRequestsAndResets pins the contract the comparison script
// relies on: every completed model request is counted, and /__reset clears the
// count.
func TestMockCountsModelRequestsAndResets(t *testing.T) {
	mux := newMockMux()
	mockHits.Store(0)
	t.Cleanup(func() { mockHits.Store(0) })

	for _, path := range []string{"/v1/chat/completions", "/v1/messages", "/v1/responses"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"model":"gpt-4o"}`)))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, rec.Code)
		}
	}

	stats := func() string {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/__stats", nil))
		return rec.Body.String()
	}
	if got := stats(); got != `{"hits":3}` {
		t.Fatalf("stats after 3 requests = %s", got)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/__reset", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("reset status = %d", rec.Code)
	}
	if got := stats(); got != `{"hits":0}` {
		t.Fatalf("stats after reset = %s", got)
	}
}

// TestMockDoesNotCountAbandonedRequest pins the other half of the contract: a
// client that timed out is a runner failure, so the mock must not count it.
// Otherwise a single 30s timeout makes hit_mock != success and voids an
// otherwise valid run for a reason that is not caching.
func TestMockDoesNotCountAbandonedRequest(t *testing.T) {
	mux := newMockMux()
	mockHits.Store(0)
	t.Cleanup(func() { mockHits.Store(0) })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"gpt-4o"}`)).WithContext(ctx)
	mux.ServeHTTP(httptest.NewRecorder(), req)

	if got := mockHits.Load(); got != 0 {
		t.Fatalf("hits after abandoned request = %d, want 0", got)
	}
}

// TestMockCounterEndpointsRejectWrongMethods keeps the control endpoints from
// being hit by a stray GET or a cached POST.
func TestMockCounterEndpointsRejectWrongMethods(t *testing.T) {
	mux := newMockMux()
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/__stats"},
		{http.MethodGet, "/__reset"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s status = %d, want 405", tc.method, tc.path, rec.Code)
		}
	}
}

func TestMockStreamComesFromJSONBody(t *testing.T) {
	for _, tc := range []struct {
		name    string
		body    string
		want    bool
		wantErr bool
	}{
		{"stream", `{"stream":true}`, true, false},
		{"json", `{"stream":false}`, false, false},
		{"malformed", `{`, false, true},
		{"trailing", `{"stream":true}{}`, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(tc.body))
			got, err := mockWantsStream(httptest.NewRecorder(), request)
			if (err != nil) != tc.wantErr || (!tc.wantErr && got != tc.want) {
				t.Fatalf("got=%v err=%v", got, err)
			}
		})
	}
}

// TestMockChatReflectsTools pins that a turn asking for a tool gets a tool
// call back. A mock that always answers with prose cannot measure the tool
// path, and the tool path is the one the matrix has to cover.
func TestMockChatReflectsTools(t *testing.T) {
	for _, tc := range []struct {
		name   string
		body   string
		stream bool
	}{
		{"stream", `{"model":"gpt-4o","stream":true,"tools":[{"type":"function","function":{"name":"mock_tool"}}]}`, true},
		{"json", `{"model":"gpt-4o","stream":false,"tools":[{"type":"function","function":{"name":"mock_tool"}}]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			features := detectMockFeatures([]byte(tc.body))
			if !features.HasTools {
				t.Fatal("tools in the request were not detected")
			}
		})
	}
}

// TestMockChatReflectsReasoning pins the reasoning trigger: an explicit effort,
// an explicit flag, or a model id that names reasoning.
func TestMockChatReflectsReasoning(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want bool
	}{
		{"effort", `{"model":"gpt-4o","reasoning_effort":"medium"}`, true},
		{"flag", `{"model":"gpt-4o","include_reasoning":true}`, true},
		{"model", `{"model":"gpt-4o-reasoning"}`, true},
		{"none", `{"model":"gpt-4o"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			features := detectMockFeatures([]byte(tc.body))
			if features.Reasoning != tc.want {
				t.Fatalf("reasoning=%v want=%v", features.Reasoning, tc.want)
			}
		})
	}
}

// TestMockDetectFeaturesToleratesGarbage keeps a body the mock cannot parse
// from taking the mock down: the gateway is the layer that reports a bad
// request, and the mock must still answer.
func TestMockDetectFeaturesToleratesGarbage(t *testing.T) {
	features := detectMockFeatures([]byte(`{not json`))
	if features.HasTools || features.Reasoning {
		t.Fatalf("garbage body produced features: %+v", features)
	}
}
