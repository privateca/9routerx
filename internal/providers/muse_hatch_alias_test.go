package providers

import (
	"slices"
	"testing"
)

func TestMuseHatchAlias(t *testing.T) {
	if got := ResolveAlias("muse-hatch"); got != "musat-web" {
		t.Errorf("ResolveAlias(muse-hatch) = %q, want musat-web", got)
	}
	if got := GetProviderAlias("musat-web"); got != "muse-hatch" {
		t.Errorf("GetProviderAlias(musat-web) = %q, want muse-hatch", got)
	}
	if got := ResolveAlias("musat"); got != "musat-web" {
		t.Errorf("ResolveAlias(musat) = %q, want musat-web", got)
	}
	if got := ResolveAlias("muse-web"); got != "yiyan-web" {
		t.Errorf("ResolveAlias(muse-web) = %q, want yiyan-web", got)
	}
	models := GetProviderModels("musat-web")
	if len(models) == 0 || !slices.Equal(GetProviderModels("muse-hatch"), models) {
		t.Errorf("muse-hatch models = %v, want %v", GetProviderModels("muse-hatch"), models)
	}
}
