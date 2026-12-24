// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"
)

// listKeysAll reads GET /api/keys and returns every row.
func listKeysAll(t *testing.T, router http.Handler) []map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/keys", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list keys: status %d: %s", rec.Code, rec.Body.String())
	}
	var listed []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("unmarshal keys: %v", err)
	}
	return listed
}

func findKeyRow(t *testing.T, rows []map[string]any, id string) map[string]any {
	t.Helper()
	for _, row := range rows {
		if row["id"] == id {
			return row
		}
	}
	t.Fatalf("key %s not in listing", id)
	return nil
}

// TestApiKeyListingCarriesPlanID pins issue #443: GET /api/keys omitted planId,
// so the Edit key & policy modal seeded its Plan dropdown from
// apiKey.planId ?? ” — always ” — and sent planId:"" on every Save, which the
// policy handler reads as a deliberate detach. The key silently lost its plan
// and its budget enforcement.
func TestApiKeyListingCarriesPlanID(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	rec := doJSON(t, router, http.MethodPost, "/api/plans", planBody(map[string]any{
		"name":        "Daily 5M",
		"limitTokens": 5000000,
		"period":      "daily",
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("create plan expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	planID, _ := decodePlan(t, rec)["id"].(string)
	if planID == "" {
		t.Fatal("create plan returned no id")
	}

	plannedID, _ := createTestKey(t, router, "planned")
	plainID, _ := createTestKey(t, router, "plain")

	rec = doJSON(t, router, http.MethodPut, "/api/keys/"+plannedID, planBody(map[string]any{"planId": planID}))
	if rec.Code != http.StatusOK {
		t.Fatalf("assign plan expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	rows := listKeysAll(t, router)
	planned := findKeyRow(t, rows, plannedID)
	got, ok := planned["planId"].(string)
	if !ok {
		t.Fatalf("GET /api/keys row has no planId field (fields: %v)", keysOf(planned))
	}
	if got != planID {
		t.Fatalf("GET /api/keys planId = %q, want %q", got, planID)
	}
	if plain := findKeyRow(t, rows, plainID); plain["planId"] != "" {
		t.Fatalf("unplanned key planId = %v, want empty string", plain["planId"])
	}

	// The modal's Save payload: every field it sends, planId seeded from what
	// the listing returned (apiKey.planId ?? ''). Before the fix that was ''
	// and the save detached the plan.
	uiSave := map[string]any{
		"rateLimitRpm":         0,
		"rateLimitTpm":         0,
		"rateLimitConcurrency": 0,
		"tokenQuota":           0,
		"queueTimeoutMs":       0,
		"expiresAt":            "",
		"metadata":             "",
		"name":                 "planned renamed",
		"planId":               planned["planId"].(string),
		"dailyCostLimit":       0,
		"requestLimit":         0,
		"requestResetInterval": 0,
		"ipWhitelist":          "",
		"systemPrompt":         "",
		"permissions":          "",
	}
	rec = doJSON(t, router, http.MethodPut, "/api/keys/"+plannedID, planBody(uiSave))
	if rec.Code != http.StatusOK {
		t.Fatalf("policy save expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	after := findKeyRow(t, listKeysAll(t, router), plannedID)
	if got, _ := after["planId"].(string); got != planID {
		t.Fatalf("planId after modal-shaped save = %q, want %q (the save detached the plan)", got, planID)
	}
}
