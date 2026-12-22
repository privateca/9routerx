package providers

import "testing"

func TestDesearchProvider_Config(t *testing.T) {
	cfg, ok := KnownProviders["desearch"]
	if !ok {
		t.Fatal("expected KnownProviders to contain 'desearch'")
	}
	if cfg.BaseURL != "https://api.desearch.ai/web" {
		t.Errorf("desearch BaseURL = %q, want https://api.desearch.ai/web", cfg.BaseURL)
	}
	if cfg.SearchURL != "https://api.desearch.ai/web" || cfg.SearchMethod != "GET" {
		t.Errorf("desearch search = %q/%q, want GET https://api.desearch.ai/web", cfg.SearchMethod, cfg.SearchURL)
	}
	if cfg.AuthHeader != "authorization" || cfg.AuthScheme != "raw" {
		t.Errorf("desearch auth = %s/%s, want authorization/raw", cfg.AuthHeader, cfg.AuthScheme)
	}
}

func TestDesearchProvider_Registry(t *testing.T) {
	meta, ok := ProviderRegistry["desearch"]
	if !ok {
		t.Fatal("expected ProviderRegistry to contain 'desearch'")
	}
	if meta.Category != CategoryAPIKey {
		t.Errorf("desearch category = %q, want %q", meta.Category, CategoryAPIKey)
	}
	if meta.AuthType != "apikey" {
		t.Errorf("desearch AuthType = %q, want apikey", meta.AuthType)
	}
	if meta.Website != "https://desearch.ai" {
		t.Errorf("desearch Website = %q, want https://desearch.ai", meta.Website)
	}
	if len(meta.ServiceKinds) != 1 || meta.ServiceKinds[0] != "webSearch" {
		t.Errorf("desearch ServiceKinds = %v, want [webSearch]", meta.ServiceKinds)
	}
}

func TestDesearchProvider_Alias(t *testing.T) {
	if got := GetProviderAlias("desearch"); got != "desearch" {
		t.Errorf("GetProviderAlias(\"desearch\") = %q, want desearch", got)
	}
}
