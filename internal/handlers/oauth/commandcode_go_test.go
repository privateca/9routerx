package oauth

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestParseCommandCodeGoCallbackURL pins the callback contract ported from
// cmdcode2api ParseCallbackURL: the payload is extracted locally, the auth URL
// pasted by mistake is named precisely, an explicit error is surfaced, and
// apiKey/state are both required.
func TestParseCommandCodeGoCallbackURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    commandCodeGoCallback
		wantErr string
	}{
		{
			name:  "full callback URL",
			input: "http://localhost:20130/callback?apiKey=user_abc&state=st_1&userId=u1&userName=Ada&keyName=laptop",
			want:  commandCodeGoCallback{APIKey: "user_abc", State: "st_1", UserID: "u1", UserName: "Ada", KeyName: "laptop"},
		},
		{
			// The dashboard handoff strips the leading '?' and passes the bare
			// query string; that is the normal auto-handed payload.
			name:  "bare query string from dashboard handoff",
			input: "apiKey=user_abc&state=st_1&userId=u1&userName=Ada&keyName=laptop",
			want:  commandCodeGoCallback{APIKey: "user_abc", State: "st_1", UserID: "u1", UserName: "Ada", KeyName: "laptop"},
		},
		{
			name:  "leading question mark only",
			input: "?apiKey=user_abc&state=st_1",
			want:  commandCodeGoCallback{APIKey: "user_abc", State: "st_1"},
		},
		{
			name:    "auth URL pasted instead of callback",
			input:   "https://commandcode.ai/studio/auth/cli?callback=http%3A%2F%2Flocalhost%3A20130%2Fcallback&state=st_1&mode=redirect",
			wantErr: "authorization link",
		},
		{
			name:    "authorization denied",
			input:   "http://localhost:20130/callback?error=access_denied&error_description=user%20refused",
			wantErr: "authorization denied: user refused",
		},
		{
			name:    "missing apiKey",
			input:   "http://localhost:20130/callback?state=st_1",
			wantErr: "missing apiKey / state",
		},
		{
			name:    "empty input",
			input:   "   ",
			wantErr: "callback link is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCommandCodeGoCallbackURL(tt.input)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("parseCommandCodeGoCallbackURL(%q) = %+v, want error containing %q", tt.input, got, tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %q, want it to contain %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseCommandCodeGoCallbackURL(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("parseCommandCodeGoCallbackURL(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
		})
	}
}

// TestHandleCommandCodeGoAuthorize builds the studio sign-in URL: the callback
// is the dashboard /callback, the state is echoed when supplied and minted
// otherwise, and mode=redirect asks the studio to hand the key back in the URL.
func TestHandleCommandCodeGoAuthorize(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantState string
	}{
		{name: "mints state when absent", query: "", wantState: ""},
		{name: "echoes supplied state", query: "?state=st_fixed", wantState: "st_fixed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewOAuthHandler(nil)
			req := httptest.NewRequest(http.MethodGet, "/api/oauth/commandcode-go/authorize"+tt.query, nil)
			req.Host = "localhost:20130"
			rec := httptest.NewRecorder()
			h.HandleCommandCodeGoAuthorize(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
			}
			var body struct {
				URL         string `json:"url"`
				AuthURL     string `json:"authUrl"`
				State       string `json:"state"`
				RedirectURI string `json:"redirectUri"`
				Provider    string `json:"provider"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			if body.URL == "" || body.URL != body.AuthURL {
				t.Errorf("url = %q, authUrl = %q, want equal and non-empty", body.URL, body.AuthURL)
			}
			if !strings.HasPrefix(body.URL, commandCodeGoStudioBase+"/studio/auth/cli?") {
				t.Errorf("url = %q, want the studio CLI auth endpoint", body.URL)
			}
			for _, want := range []string{"mode=redirect", "callback=http%3A%2F%2Flocalhost%3A20130%2Fcallback"} {
				if !strings.Contains(body.URL, want) {
					t.Errorf("url = %q, want it to contain %q", body.URL, want)
				}
			}
			if body.RedirectURI != "http://localhost:20130/callback" {
				t.Errorf("redirectUri = %q, want http://localhost:20130/callback", body.RedirectURI)
			}
			if body.Provider != "commandcode-go" {
				t.Errorf("provider = %q, want commandcode-go", body.Provider)
			}
			if tt.wantState != "" {
				if body.State != tt.wantState {
					t.Errorf("state = %q, want %q", body.State, tt.wantState)
				}
			} else if len(body.State) != 32 {
				t.Errorf("minted state = %q (len %d), want 32 random chars", body.State, len(body.State))
			}
		})
	}
}
