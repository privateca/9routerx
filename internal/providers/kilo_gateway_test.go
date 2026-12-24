// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import (
	"slices"
	"testing"
)

// kiloGatewayActiveFreeIDs is the live snapshot of the Kilo Gateway anonymous
// lane taken 2026-12-22: GET https://api.kilo.ai/api/gateway/models (no auth,
// HTTP 200) lists 15 models with isFree:true out of 480.
var kiloGatewayActiveFreeIDs = []string{
	"kilo-auto/free",
	"upstage/solar-mini-4-5-free",
	"prime-intellect/intellect-4:free",
	"scaledown/toolcall-fast:free",
	"~recursive/flint-latest:free",
	"recursive/flint-v1.1:free",
	"scaledown/toolcall:free",
	"liquid/lfm-3-1.7b:free",
	"nvidia/nemotron-3.5-super-vl:free",
	"nvidia/nemotron-3.5-lightning:free",
	"nvidia/nemotron-3-ultra-550b-a55b:free",
	"nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free",
	"openrouter/free",
	"reflection/beam-contributor",
	"stealth/glyph-cluster",
}

// kiloGatewayDiscontinuedFreeIDs were in the catalogue before the probe and are
// absent from the upstream isFree list now: kept for provenance, filtered from
// access by freeBudgetGrantsAccess.
var kiloGatewayDiscontinuedFreeIDs = []string{
	"tencent/hy3:free",
	"stepfun/step-3.7-flash:free",
	"poolside/laguna-xs-2.1:free",
	"poolside/laguna-m.1:free",
	"cohere/north-mini-code:free",
	"nvidia/nemotron-3-super-120b-a12b:free",
	"nvidia/nemotron-3.5-content-safety:free",
	"kwaipilot/kat-coder-pro-v2.5:free",
}

func TestKiloGatewayAuthOptional(t *testing.T) {
	meta, ok := ProviderRegistry["kilo-gateway"]
	if !ok {
		t.Fatal("expected ProviderRegistry to contain 'kilo-gateway'")
	}
	if meta.AuthType != "optional" {
		t.Errorf("kilo-gateway AuthType = %q, want optional", meta.AuthType)
	}
	if !meta.NoAuth {
		t.Error("kilo-gateway NoAuth must be true: it drives the dashboard NoAuthProxyCard (no key field, proxy pool selector); the paid auto tiers are guarded by cfg.AuthOptional in KnownProviders, not by this metadata flag")
	}
	if !IsNoAuthProvider("kilo-gateway") {
		t.Error("IsNoAuthProvider(kilo-gateway) = false, want true")
	}
	inNoAuthSet := false
	for _, m := range NoAuthProviders() {
		if m.ID == "kilo-gateway" {
			inNoAuthSet = true
			break
		}
	}
	if !inNoAuthSet {
		t.Error("NoAuthProviders() must contain kilo-gateway so the dashboard renders the keyless card with proxy pool selector")
	}
	cfg, ok := KnownProviders["kilo-gateway"]
	if !ok {
		t.Fatal("expected KnownProviders to contain 'kilo-gateway'")
	}
	if !cfg.AuthOptional || cfg.NoAuth {
		t.Errorf("kilo-gateway config AuthOptional=%v NoAuth=%v, want AuthOptional=true NoAuth=false", cfg.AuthOptional, cfg.NoAuth)
	}
}

func TestKiloGatewayFreeCatalogSnapshot(t *testing.T) {
	var active, discontinued []string
	for _, entry := range freeModelCatalog {
		if entry.Provider != "kilo-gateway" {
			continue
		}
		if freeBudgetGrantsAccess(entry.FreeType) {
			active = append(active, entry.ModelID)
		} else {
			discontinued = append(discontinued, entry.ModelID)
		}
	}
	if len(active) != 15 {
		t.Errorf("active kilo-gateway free models = %d, want 15", len(active))
	}
	if len(discontinued) != 8 {
		t.Errorf("discontinued kilo-gateway free models = %d, want 8", len(discontinued))
	}
	if len(active)+len(discontinued) != 23 {
		t.Errorf("total kilo-gateway catalogue entries = %d, want 23", len(active)+len(discontinued))
	}

	seen := make(map[string]bool, len(active))
	for _, id := range active {
		if seen[id] {
			t.Errorf("duplicate active kilo-gateway id %q", id)
		}
		seen[id] = true
	}
	for _, want := range kiloGatewayActiveFreeIDs {
		if !seen[want] {
			t.Errorf("active catalogue is missing %q", want)
		}
	}
	if len(seen) != len(kiloGatewayActiveFreeIDs) {
		t.Errorf("active catalogue ids = %d, want exactly the %d snapshot ids", len(seen), len(kiloGatewayActiveFreeIDs))
	}

	gone := make(map[string]bool, len(discontinued))
	for _, id := range discontinued {
		gone[id] = true
	}
	for _, want := range kiloGatewayDiscontinuedFreeIDs {
		if !gone[want] {
			t.Errorf("discontinued catalogue is missing %q", want)
		}
	}

	byID := ProviderModels["kilo-gateway"]
	byAlias := ProviderModels["kgw"]
	if !slices.Equal(byID, byAlias) {
		t.Errorf("ProviderModels kilo-gateway and kgw differ:\n  id:    %v\n  alias: %v", byID, byAlias)
	}
	for _, id := range byID {
		if gone[id] {
			t.Errorf("discovery list still carries discontinued id %q", id)
		}
	}
}
