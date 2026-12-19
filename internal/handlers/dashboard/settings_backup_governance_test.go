package dashboard

import (
	"context"
	"testing"
)

// A backup restore must not silently drop the per-key governance columns:
// a key that came back without its expiry, plan, daily cost ceiling, IP
// whitelist, permissions, or request cap would be unrestricted again while
// the restore reported success. The combo budget ceiling has the same
// failure mode.
func TestBackupRoundTrip_PreservesGovernanceColumns(t *testing.T) {
	srcRepo, srcCleanup := setupSettingsTestDB(t)
	defer srcCleanup()

	if _, err := srcRepo.RawDB().Exec(
		`INSERT INTO apiKeys(id, key, name, machineId, isActive, createdAt,
		        expiresAt, lastUsedAt, usedCount, metadata, quotaResetId, planId,
		        dailyCostLimit, costSpent, costDay, ipWhitelist, systemPrompt,
		        permissions, requestLimit, usedRequests, requestResetInterval,
		        requestResetAt, billingTeamId, hiddenModels)
		 VALUES('key-1', 'sk-test-governance', 'governed', 'machine-1', 1,
		        '2026-01-01T00:00:00Z',
		        '2027-06-30T00:00:00Z', '2026-12-01T10:00:00Z', 42,
		        '{"tier":"gold"}', 777, 'plan-pro',
		        12.5, 3.25, '2026-12-18', '["203.0.113.0/24"]', 'be terse',
		        '{"chat":true}', 1000, 250, 60,
		        '2026-12-19T00:00:00Z', 'team-9', '["secret-*"]')`,
	); err != nil {
		t.Fatalf("seed api key: %v", err)
	}
	if _, err := srcRepo.RawDB().Exec(
		`INSERT INTO combos(id, name, kind, models, matchRules, createdAt, updatedAt,
		        budgetLimitMicros, budgetPeriod)
		 VALUES('combo-1', 'governed-combo', 'llm', '["openai/gpt-5"]', '[]',
		        '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z', 5000000, 'monthly')`,
	); err != nil {
		t.Fatalf("seed combo: %v", err)
	}

	exported, err := NewDashboardHandler(srcRepo).ExportDatabaseJSON(context.Background())
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()
	if err := NewDashboardHandler(dstRepo).ImportDatabaseJSON(context.Background(), exported); err != nil {
		t.Fatalf("import: %v", err)
	}

	var (
		expiresAt, lastUsedAt, metadata, planID, costDay, ipWhitelist string
		systemPrompt, permissions, requestResetAt, billingTeamID      string
		hiddenModels                                                  string
		usedCount, quotaResetID, requestLimit, usedRequests           int
		requestResetInterval                                          int
		dailyCostLimit, costSpent                                     float64
	)
	err = dstRepo.RawDB().QueryRow(
		`SELECT expiresAt, lastUsedAt, usedCount, metadata, quotaResetId, planId,
		        dailyCostLimit, costSpent, costDay, ipWhitelist, systemPrompt,
		        permissions, requestLimit, usedRequests, requestResetInterval,
		        requestResetAt, billingTeamId, hiddenModels
		   FROM apiKeys WHERE id = 'key-1'`,
	).Scan(&expiresAt, &lastUsedAt, &usedCount, &metadata, &quotaResetID, &planID,
		&dailyCostLimit, &costSpent, &costDay, &ipWhitelist, &systemPrompt,
		&permissions, &requestLimit, &usedRequests, &requestResetInterval,
		&requestResetAt, &billingTeamID, &hiddenModels)
	if err != nil {
		t.Fatalf("read restored api key: %v", err)
	}

	stringsWant := map[string][2]string{
		"expiresAt":      {expiresAt, "2027-06-30T00:00:00Z"},
		"lastUsedAt":     {lastUsedAt, "2026-12-01T10:00:00Z"},
		"metadata":       {metadata, `{"tier":"gold"}`},
		"planId":         {planID, "plan-pro"},
		"costDay":        {costDay, "2026-12-18"},
		"ipWhitelist":    {ipWhitelist, `["203.0.113.0/24"]`},
		"systemPrompt":   {systemPrompt, "be terse"},
		"permissions":    {permissions, `{"chat":true}`},
		"requestResetAt": {requestResetAt, "2026-12-19T00:00:00Z"},
		"billingTeamId":  {billingTeamID, "team-9"},
		"hiddenModels":   {hiddenModels, `["secret-*"]`},
	}
	for col, pair := range stringsWant {
		if pair[0] != pair[1] {
			t.Errorf("apiKeys.%s = %q after restore, want %q", col, pair[0], pair[1])
		}
	}
	intsWant := map[string][2]int{
		"usedCount":            {usedCount, 42},
		"quotaResetId":         {quotaResetID, 777},
		"requestLimit":         {requestLimit, 1000},
		"usedRequests":         {usedRequests, 250},
		"requestResetInterval": {requestResetInterval, 60},
	}
	for col, pair := range intsWant {
		if pair[0] != pair[1] {
			t.Errorf("apiKeys.%s = %d after restore, want %d", col, pair[0], pair[1])
		}
	}
	if dailyCostLimit != 12.5 {
		t.Errorf("apiKeys.dailyCostLimit = %v after restore, want 12.5", dailyCostLimit)
	}
	if costSpent != 3.25 {
		t.Errorf("apiKeys.costSpent = %v after restore, want 3.25", costSpent)
	}

	var budgetLimitMicros int
	var budgetPeriod string
	err = dstRepo.RawDB().QueryRow(
		`SELECT budgetLimitMicros, budgetPeriod FROM combos WHERE id = 'combo-1'`,
	).Scan(&budgetLimitMicros, &budgetPeriod)
	if err != nil {
		t.Fatalf("read restored combo: %v", err)
	}
	if budgetLimitMicros != 5000000 {
		t.Errorf("combos.budgetLimitMicros = %d after restore, want 5000000", budgetLimitMicros)
	}
	if budgetPeriod != "monthly" {
		t.Errorf("combos.budgetPeriod = %q after restore, want %q", budgetPeriod, "monthly")
	}
}

// A backup written before these columns existed carries none of them; the
// restore must still succeed and land the column defaults, not fail.
func TestBackupImport_LegacyPayloadWithoutGovernanceColumns(t *testing.T) {
	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()

	legacy := []byte(`{
		"apiKeys": [{"id": "key-old", "key": "sk-legacy", "name": "old",
		             "isActive": true, "createdAt": "2025-01-01T00:00:00Z"}],
		"combos": [{"id": "combo-old", "name": "old-combo", "kind": "llm",
		            "models": ["openai/gpt-5"],
		            "createdAt": "2025-01-01T00:00:00Z",
		            "updatedAt": "2025-01-01T00:00:00Z"}]
	}`)
	if err := NewDashboardHandler(dstRepo).ImportDatabaseJSON(context.Background(), legacy); err != nil {
		t.Fatalf("legacy import: %v", err)
	}

	var expiresAt, planID, budgetPeriod string
	var dailyCostLimit float64
	var budgetLimitMicros int
	if err := dstRepo.RawDB().QueryRow(
		`SELECT expiresAt, planId, dailyCostLimit FROM apiKeys WHERE id = 'key-old'`,
	).Scan(&expiresAt, &planID, &dailyCostLimit); err != nil {
		t.Fatalf("read legacy api key: %v", err)
	}
	if expiresAt != "" || planID != "" || dailyCostLimit != 0 {
		t.Errorf("legacy key governance = (%q, %q, %v), want defaults", expiresAt, planID, dailyCostLimit)
	}
	if err := dstRepo.RawDB().QueryRow(
		`SELECT budgetLimitMicros, budgetPeriod FROM combos WHERE id = 'combo-old'`,
	).Scan(&budgetLimitMicros, &budgetPeriod); err != nil {
		t.Fatalf("read legacy combo: %v", err)
	}
	if budgetLimitMicros != 0 || budgetPeriod != "" {
		t.Errorf("legacy combo budget = (%d, %q), want defaults", budgetLimitMicros, budgetPeriod)
	}
}
