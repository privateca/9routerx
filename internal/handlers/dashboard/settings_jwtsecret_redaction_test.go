// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestSettingsJWTSecretRedaction proves jwtSecret never leaves the dashboard
// API, while the older oidcClientSecret redaction keeps working.
func TestSettingsJWTSecretRedaction(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const (
		jwtCanary  = "x-hunt-canary-9rx"
		oidcCanary = "oidc-canary-9rx"
	)
	put := func(body string) int {
		req := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}
	get := func(path string) (int, string) {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	if code := put(`{"jwtSecret":"` + jwtCanary + `","oidcClientSecret":"` + oidcCanary + `"}`); code != http.StatusOK {
		t.Fatalf("PUT settings: status = %d, want 200", code)
	}

	code, body := get("/api/settings")
	if code != http.StatusOK {
		t.Fatalf("GET settings: status = %d, want 200", code)
	}
	if strings.Contains(body, jwtCanary) {
		t.Errorf("GET /api/settings leaked jwtSecret: %s", body)
	}
	if strings.Contains(body, oidcCanary) {
		t.Errorf("GET /api/settings leaked oidcClientSecret: %s", body)
	}

	code, body = get("/api/settings/history?key=jwtSecret")
	if code != http.StatusOK {
		t.Fatalf("GET settings history: status = %d, want 200", code)
	}
	if strings.Contains(body, jwtCanary) {
		t.Errorf("GET /api/settings/history leaked jwtSecret: %s", body)
	}
}
