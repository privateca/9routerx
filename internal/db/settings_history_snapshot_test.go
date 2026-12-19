// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"strings"
	"testing"
)

// TestSettingsHistoryRecordsNestedStrategyMutation pins the snapshot: writers
// that mutate a nested map in place (SetProviderStrategy and friends) must
// still produce a history entry whose old image differs from the new one.
func TestSettingsHistoryRecordsNestedStrategyMutation(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := EnsureKeiRouterTables(repo.RawDB()); err != nil {
		t.Fatalf("ensure keirouter tables: %v", err)
	}
	if err := repo.UpdateSettingsRaw(map[string]any{
		"providerStrategies": map[string]any{
			"openai": map[string]any{"stickyLimit": float64(3)},
		},
	}); err != nil {
		t.Fatalf("seed strategies: %v", err)
	}
	before, err := repo.GetSettingsHistory("providerStrategies", 100)
	if err != nil {
		t.Fatalf("read history before: %v", err)
	}

	if err := repo.SetProviderStrategy("openai", ProviderStrategy{StickyLimit: 9}); err != nil {
		t.Fatalf("set provider strategy: %v", err)
	}
	after, err := repo.GetSettingsHistory("providerStrategies", 100)
	if err != nil {
		t.Fatalf("read history after: %v", err)
	}
	if len(after) != len(before)+1 {
		t.Fatalf("history entries = %d, want %d (nested mutation recorded)", len(after), len(before)+1)
	}
	latest := after[0]
	if latest.OldValue == latest.NewValue {
		t.Errorf("old and new images identical: %s", latest.OldValue)
	}
	if !strings.Contains(latest.OldValue, `"stickyLimit":3`) {
		t.Errorf("old image = %s, want stickyLimit 3", latest.OldValue)
	}
	if !strings.Contains(latest.NewValue, `"stickyLimit":9`) {
		t.Errorf("new image = %s, want stickyLimit 9", latest.NewValue)
	}
}

// TestSettingsHistoryRollbackLargeValue pins rollback for values whose JSON
// exceeds the 4KB display cap: the stored rollback payload must stay whole.
func TestSettingsHistoryRollbackLargeValue(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := EnsureKeiRouterTables(repo.RawDB()); err != nil {
		t.Fatalf("ensure keirouter tables: %v", err)
	}
	big := strings.Repeat("x", 6000)
	if err := repo.UpdateSettingsRaw(map[string]any{"navProbe": big}); err != nil {
		t.Fatalf("seed big value: %v", err)
	}
	if err := repo.UpdateSettingsRaw(map[string]any{"navProbe": "small"}); err != nil {
		t.Fatalf("shrink value: %v", err)
	}
	entries, err := repo.GetSettingsHistory("navProbe", 10)
	if err != nil {
		t.Fatalf("read history: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no history entries recorded")
	}
	if err := repo.RollbackSettingsKey(entries[0].ID, "test"); err != nil {
		t.Fatalf("rollback large value: %v", err)
	}
	raw, err := repo.GetSettingsRaw()
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if got, _ := raw["navProbe"].(string); got != big {
		t.Errorf("rolled back value length = %d, want %d", len(got), len(big))
	}
}
