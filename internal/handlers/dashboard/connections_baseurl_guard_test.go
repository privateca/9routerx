// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdateConnectionRejectsLoopbackBaseURL(t *testing.T) {
	// TestMain opts the dashboard suite into private networking; this test
	// proves the remote-caller default for updates as well as creates.
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "false")
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	connID := "conn-test-update-loopback"
	if err := repo.CreateProviderConnection(connID, "clinepass", "apikey", "Cline Conn", "test-key"); err != nil {
		t.Fatalf("failed to create connection: %v", err)
	}
	initialData := `{"providerSpecificData":{"baseUrl":"https://api.example.com"}}`
	if err := repo.UpdateConnectionData(connID, initialData); err != nil {
		t.Fatalf("failed to initialize connection data: %v", err)
	}

	body := `{"providerSpecificData":{"baseUrl":"http://127.0.0.1:9"}}`
	req := httptest.NewRequest(http.MethodPut, "/api/connections/"+connID, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("PUT /api/connections/%s with loopback baseUrl = %d, want 400 (%s)", connID, w.Code, w.Body.String())
	}
	conn, err := repo.GetProviderConnectionByID(connID)
	if err != nil {
		t.Fatalf("failed to fetch connection: %v", err)
	}
	if conn.Data != initialData {
		t.Fatalf("rejected update changed stored data: got %s, want %s", conn.Data, initialData)
	}
}
