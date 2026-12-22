// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRefreshOpencodeJSONGrant(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("refresh request = %s %s", r.Method, r.Header.Get("Content-Type"))
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode refresh body: %v", err)
		}
		if body["client_id"] != "opencode-cli" || body["grant_type"] != "refresh_token" || body["refresh_token"] != "old-refresh" || body["org_id"] != "org-1" {
			t.Errorf("refresh body = %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600,"org_id":"org-2"}`))
	}))
	defer srv.Close()

	oldURL := opencodeTokenURL
	opencodeTokenURL = srv.URL
	t.Cleanup(func() { opencodeTokenURL = oldURL })

	for _, provider := range []string{"opencode-go", "opencode-zen"} {
		t.Run(provider, func(t *testing.T) {
			fn := Get(provider)
			if fn == nil {
				t.Fatalf("no refresher registered for %s", provider)
			}
			res, err := fn(t.Context(), &Params{
				Client:               srv.Client(),
				Provider:             provider,
				RefreshToken:         "old-refresh",
				ProviderSpecificData: map[string]string{"orgId": "org-1"},
			})
			if err != nil {
				t.Fatalf("refresh %s: %v", provider, err)
			}
			if res.AccessToken != "new-access" || res.RefreshToken != "new-refresh" || res.ExpiresIn != 3600 {
				t.Errorf("%s token result = %+v", provider, res)
			}
			if res.ProviderSpecificData["orgId"] != "org-2" {
				t.Errorf("%s orgId = %v", provider, res.ProviderSpecificData["orgId"])
			}
		})
	}
}
