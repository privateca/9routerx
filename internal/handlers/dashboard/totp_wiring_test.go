// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestTOTPRouteWiringShape guards the four TOTP endpoints staying registered.
// They are not admin-only: every dashboard scope may inspect its own security
// state, and enroll/disable verify the factor themselves.
func TestTOTPRouteWiringShape(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	cases := []struct{ method, path string }{
		{http.MethodGet, "/api/totp/status"},
		{http.MethodPost, "/api/totp/enroll/start"},
		{http.MethodPost, "/api/totp/enroll/verify"},
		{http.MethodPost, "/api/totp/disable"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d, want a registered handler", tc.method, tc.path, rec.Code)
		}
	}
}
