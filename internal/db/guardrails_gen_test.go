// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"path/filepath"
	"testing"
)

// TestGuardrailPolicyGenerationBumpsOnWrites pins the invalidation signal the
// chat policy cache relies on: every policy write — create, update, delete —
// moves GuardrailPolicyGeneration.
func TestGuardrailPolicyGenerationBumpsOnWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.sqlite")
	database, err := OpenDatabase(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer database.Close()
	if err := EnsureCoreSchema(database); err != nil {
		t.Fatalf("core schema: %v", err)
	}
	r := NewRepo(database)

	if got := r.GuardrailPolicyGeneration(); got != 0 {
		t.Fatalf("fresh repo generation = %d, want 0", got)
	}
	p := &GuardrailPolicy{ID: "gen-policy", Scope: "global", Name: "p", Enabled: true, Config: `{"detectors":["pii"],"action":"block"}`}
	if err := r.CreateGuardrailPolicy(p); err != nil {
		t.Fatalf("CreateGuardrailPolicy: %v", err)
	}
	if got := r.GuardrailPolicyGeneration(); got != 1 {
		t.Fatalf("generation after create = %d, want 1", got)
	}
	p.Enabled = false
	if err := r.UpdateGuardrailPolicy(p); err != nil {
		t.Fatalf("UpdateGuardrailPolicy: %v", err)
	}
	if got := r.GuardrailPolicyGeneration(); got != 2 {
		t.Fatalf("generation after update = %d, want 2", got)
	}
	if err := r.DeleteGuardrailPolicy(p.ID); err != nil {
		t.Fatalf("DeleteGuardrailPolicy: %v", err)
	}
	if got := r.GuardrailPolicyGeneration(); got != 3 {
		t.Fatalf("generation after delete = %d, want 3", got)
	}

	var nilRepo *Repo
	if got := nilRepo.GuardrailPolicyGeneration(); got != 0 {
		t.Fatalf("nil repo generation = %d, want 0", got)
	}
}
