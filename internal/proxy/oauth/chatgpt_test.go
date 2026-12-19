// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseEarliestRefresh(t *testing.T) {
	cases := []struct {
		raw  string
		want time.Time
		ok   bool
	}{
		{"1765000000", time.Unix(1765000000, 0), true},
		{"1765000000000", time.Unix(1765000000, 0), true},
		{"2026-12-01T00:00:00Z", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), true},
		{"", time.Time{}, false},
		{"not-a-date", time.Time{}, false},
	}
	for _, tc := range cases {
		got, ok := parseEarliestRefresh(tc.raw)
		if ok != tc.ok || !got.Equal(tc.want) {
			t.Errorf("parseEarliestRefresh(%q) = %v,%v want %v,%v", tc.raw, got, ok, tc.want, tc.ok)
		}
	}
}

func TestRefreshChatGPTPlanGatesOnEarliestRefresh(t *testing.T) {
	_, err := refreshChatGPTPlan(context.Background(), &Params{
		RefreshToken:         "rt",
		ProviderSpecificData: map[string]string{"clientId": "oaiapp_x", "earliestRefreshAt": "2999-01-01T00:00:00Z"},
	})
	if err == nil || !strings.Contains(err.Error(), "not available until") {
		t.Fatalf("err = %v, want the earliest-refresh gate", err)
	}
}

func TestRefreshChatGPTPlanRequiresClientID(t *testing.T) {
	_, err := refreshChatGPTPlan(context.Background(), &Params{RefreshToken: "rt"})
	if err == nil || !strings.Contains(err.Error(), "missing clientId") {
		t.Fatalf("err = %v, want the missing clientId error", err)
	}
}

func TestRefreshChatGPTPlanPostsResourceAndKeepsEarliest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if got := r.Form.Get("client_id"); got != "oaiapp_x" {
			t.Errorf("client_id = %q", got)
		}
		if got := r.Form.Get("resource"); got != chatGPTPlanResource {
			t.Errorf("resource = %q", got)
		}
		if got := r.Form.Get("grant_type"); got != "refresh_token" {
			t.Errorf("grant_type = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"at","refresh_token":"rt2","expires_in":3600,"scope":"openid chatgpt.tokens.use.direct","earliest_refresh_at":1765000000}`))
	}))
	defer srv.Close()
	old := chatGPTPlanTokenURL
	chatGPTPlanTokenURL = srv.URL
	defer func() { chatGPTPlanTokenURL = old }()

	res, err := refreshChatGPTPlan(context.Background(), &Params{
		Client:               srv.Client(),
		RefreshToken:         "rt",
		ProviderSpecificData: map[string]string{"clientId": "oaiapp_x"},
	})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if res.AccessToken != "at" || res.RefreshToken != "rt2" {
		t.Errorf("tokens = %q/%q", res.AccessToken, res.RefreshToken)
	}
	if res.ProviderSpecificData["earliestRefreshAt"] != "1765000000" {
		t.Errorf("earliestRefreshAt = %v", res.ProviderSpecificData["earliestRefreshAt"])
	}
	if res.ProviderSpecificData["scopes"] != "openid chatgpt.tokens.use.direct" {
		t.Errorf("scopes = %v", res.ProviderSpecificData["scopes"])
	}
}
