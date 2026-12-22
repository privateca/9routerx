// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHandleDeleteApiKey_MissingReturns404 pins the DELETE contract: an id
// that exists is deleted, an id that never existed is a 404, not a no-op 200.
func TestHandleDeleteApiKey_MissingReturns404(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const keyID = "key-delete-404"
	if err := repo.CreateApiKey(keyID, "sk-delete-404", "Delete me", "machine-1"); err != nil {
		t.Fatalf("create api key: %v", err)
	}

	del := func(id string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodDelete, "/api/keys/"+id, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// 1. Existing id: 200 and the row is really gone.
	if rec := del(keyID); rec.Code != http.StatusOK {
		t.Fatalf("delete existing api key: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if got, err := repo.GetApiKeyByID(keyID); err != nil || got != nil {
		t.Fatalf("api key still present after delete: key=%v err=%v", got, err)
	}

	// 2. Random missing id: 404.
	if rec := del("key-never-existed"); rec.Code != http.StatusNotFound {
		t.Fatalf("delete missing api key: status = %d, want 404: %s", rec.Code, rec.Body.String())
	}

	// 3 and 4. Path-like id: 404 whose body names the reason.
	rec := del("..")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete path-like api key: status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "apiKey not found") {
		t.Fatalf("404 body = %q, want it to contain %q", rec.Body.String(), "apiKey not found")
	}
}
