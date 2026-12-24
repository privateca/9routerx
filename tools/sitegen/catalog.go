// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// catalogCounts is tools/sitegen/counts.json, the snapshot
// `go run ./tools/sitegen/providercount` writes from providers.KnownProviders,
// ClassifyProvider and freemodels.go. The landing reads its numbers from here
// so the site and every GEN:PROVIDERCOUNT marker in the docs quote one source;
// providercount/docs_counts_test.go fails when the snapshot drifts from the
// live catalog.
type catalogCounts struct {
	Total           int `json:"total"`
	APIKey          int `json:"apikey"`
	OAuth           int `json:"oauth"`
	FreeTier        int `json:"freeTier"`
	Free            int `json:"free"`
	WebCookie       int `json:"webCookie"`
	Sponsorship     int `json:"sponsorship"`
	FreeModels      int `json:"freeModels"`
	FreeProviders   int `json:"freeProviders"`
	Keyless         int `json:"keyless"`
	BuildTargets    int `json:"buildTargets"`
	MCPTools        int `json:"mcpTools"`
	ComboStrategies int `json:"comboStrategies"`
}

// FreeAll is the docs' "free" figure: both free categories folded together,
// the same sum the freeAll marker renders.
func (c catalogCounts) FreeAll() int { return c.FreeTier + c.Free }

// loadCatalogCounts reads counts.json from the repository root (production)
// or from tools/sitegen (package tests). A missing file is a zero value, not an
// error: fixture renders then omit every number rather than invent one. A file
// that exists but does not parse is an error — a corrupt snapshot must fail
// the build, not publish zeros.
func loadCatalogCounts() (catalogCounts, error) {
	var c catalogCounts
	data, ok := readFirst(filepath.Join("tools", "sitegen", "counts.json"), "counts.json")
	if !ok {
		return c, nil
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("parse counts.json: %w", err)
	}
	return c, nil
}

// readFirst returns the first of paths that can be read.
func readFirst(paths ...string) ([]byte, bool) {
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil {
			return data, true
		}
	}
	return nil, false
}

// registryEntry is the slice of a ProviderMeta literal the site needs.
type registryEntry struct {
	ID       string
	Name     string
	Category string
	Hidden   bool
}

var (
	registryNameRE     = regexp.MustCompile(`\bName:\s*"([^"]*)"`)
	registryCategoryRE = regexp.MustCompile(`\bCategory:\s*(Category[A-Za-z]+)`)
	registryKeyRE      = regexp.MustCompile(`^\t"([^"]+)": \{\s*$`)
)

// parseRegistry line-scans internal/providers/provider_registry.go. The file
// is one generated map literal ("DO NOT EDIT"), so a top-level key is exactly a
// line indented one tab and shaped `"id": {`, and the first Name/Category after
// it belong to that entry (nested Notice/Region/Fetcher blocks carry neither).
// Hidden matches the field name exactly so HiddenKinds never counts.
func parseRegistry(data []byte) map[string]registryEntry {
	out := map[string]registryEntry{}
	var cur *registryEntry
	flush := func() {
		if cur != nil {
			out[cur.ID] = *cur
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if m := registryKeyRE.FindStringSubmatch(line); m != nil {
			flush()
			cur = &registryEntry{ID: m[1]}
			continue
		}
		if cur == nil {
			continue
		}
		if cur.Name == "" {
			if m := registryNameRE.FindStringSubmatch(line); m != nil {
				cur.Name = m[1]
			}
		}
		if cur.Category == "" {
			if m := registryCategoryRE.FindStringSubmatch(line); m != nil {
				cur.Category = m[1]
			}
		}
		if name, value, ok := cutYAMLishField(strings.TrimSpace(line)); ok && name == "Hidden" {
			cur.Hidden = value == "true"
		}
	}
	flush()
	return out
}

// cutYAMLishField splits a struct-field line like `Hidden:       true,` into
// its name and value.
func cutYAMLishField(line string) (name, value string, ok bool) {
	idx := strings.Index(line, ":")
	if idx <= 0 {
		return "", "", false
	}
	value = strings.TrimSpace(line[idx+1:])
	value = strings.TrimSuffix(value, ",")
	return strings.TrimSpace(line[:idx]), value, true
}

// freeProviderInfo is what freemodels.go says about one provider.
type freeProviderInfo struct {
	Models  int
	Keyless int
}

// parseFreeCatalogByProvider groups the freemodels.go rows by provider id,
// using the same row shape parseFreeCatalogCounts reads.
func parseFreeCatalogByProvider(data []byte) map[string]freeProviderInfo {
	out := map[string]freeProviderInfo{}
	for _, row := range freeCatalogRowRE.FindAllSubmatch(data, -1) {
		if string(row[2]) == "regimeDiscontinued" {
			continue
		}
		info := out[string(row[1])]
		info.Models++
		if string(row[2]) == "regimeKeyless" {
			info.Keyless++
		}
		out[string(row[1])] = info
	}
	return out
}

// catalogCardSpec is one landing card about the provider catalog. Examples are
// provider IDs, never display names: the name printed on the page is read from
// the registry at build time, and every example must satisfy the card's
// constraints or the build fails — a card can no longer show a provider in a
// category it does not belong to (the old landing listed Chutes AI as a free
// tier and Gemini Web as keyless; neither was true).
type catalogCardSpec struct {
	Label      string
	Count      func(catalogCounts) int
	Categories []string
	// NeedFreeRows requires at least one freemodels.go row for the example;
	// NeedKeyless requires at least one regimeKeyless row.
	NeedFreeRows bool
	NeedKeyless  bool
	Examples     []string
	Note         string
	Href         string
}

// catalogCard is a resolved, renderable card.
type catalogCard struct {
	Label    string
	Count    int
	Examples []string
	Note     string
	Href     string
}

// landingCatalogCards is the catalog breakdown on the landing. Counts are the
// counts.json categories; notes are the claims the linked page makes.
var landingCatalogCards = []catalogCardSpec{
	{
		Label: "API-key provider entries", Count: func(c catalogCounts) int { return c.APIKey },
		Categories: []string{"CategoryAPIKey"},
		Examples:   []string{"openai", "anthropic", "groq"},
		Note:       "Paste a provider key in Dashboard → Providers.",
		Href:       "providers.html",
	},
	{
		Label: "OAuth provider entries", Count: func(c catalogCounts) int { return c.OAuth },
		Categories: []string{"CategoryOAuth"},
		Examples:   []string{"antigravity", "trae", "zed"},
		Note:       "Sign in from the dashboard; tokens refresh automatically.",
		Href:       "providers.html#oauth-flows",
	},
	{
		Label: "Free and free-tier entries", Count: func(c catalogCounts) int { return c.FreeAll() },
		Categories:   []string{"CategoryFree", "CategoryFreeTier"},
		NeedFreeRows: true,
		Examples:     []string{"opencode", "gemini", "openrouter"},
		Note:         "Quotas and availability are set by each provider and can change.",
		Href:         "free-models.html",
	},
	{
		Label: "Web-cookie entries", Count: func(c catalogCounts) int { return c.WebCookie },
		Categories: []string{"CategoryWebCookie"},
		Examples:   []string{"gemini-web", "deepseek-web", "perplexity-web"},
		Note:       "Browser-session lanes, off by default. Read the compliance page first.",
		Href:       "compliance.html",
	},
	{
		Label: "Keyless models", Count: func(c catalogCounts) int { return c.Keyless },
		NeedKeyless: true,
		Examples:    []string{"opencode", "blackbox", "antigravity"},
		Note:        "No upstream API key. Antigravity still needs one Google sign-in.",
		Href:        "free-models.html",
	},
}

// buildCatalogCards resolves the specs against the registry and the free
// catalog. An example that is missing, hidden, or outside the card's
// constraints is an error naming it — never a silent drop.
func buildCatalogCards(specs []catalogCardSpec, counts catalogCounts, registry map[string]registryEntry, free map[string]freeProviderInfo) ([]catalogCard, error) {
	cards := make([]catalogCard, 0, len(specs))
	for _, spec := range specs {
		card := catalogCard{Label: spec.Label, Count: spec.Count(counts), Note: spec.Note, Href: spec.Href}
		for _, id := range spec.Examples {
			name, err := resolveExample(spec, id, registry, free)
			if err != nil {
				return nil, err
			}
			card.Examples = append(card.Examples, name)
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func resolveExample(spec catalogCardSpec, id string, registry map[string]registryEntry, free map[string]freeProviderInfo) (string, error) {
	entry, ok := registry[id]
	if !ok || entry.Name == "" {
		return "", fmt.Errorf("catalog card %q: provider %q is not in provider_registry.go", spec.Label, id)
	}
	if entry.Hidden {
		return "", fmt.Errorf("catalog card %q: provider %q is hidden in the dashboard catalog", spec.Label, id)
	}
	if len(spec.Categories) > 0 && !containsString(spec.Categories, entry.Category) {
		return "", fmt.Errorf("catalog card %q: provider %q is %s, want one of %v", spec.Label, id, entry.Category, spec.Categories)
	}
	if spec.NeedFreeRows && free[id].Models == 0 {
		return "", fmt.Errorf("catalog card %q: provider %q has no free-model rows in freemodels.go", spec.Label, id)
	}
	if spec.NeedKeyless && free[id].Keyless == 0 {
		return "", fmt.Errorf("catalog card %q: provider %q has no keyless rows in freemodels.go", spec.Label, id)
	}
	return entry.Name, nil
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// loadLandingCatalogCards reads the registry and the free catalog from the
// repository and resolves the landing cards. Missing sources (a fixture render
// from a temp dir) yield no cards and no error.
func loadLandingCatalogCards(counts catalogCounts) ([]catalogCard, error) {
	reg, ok := readFirst(
		filepath.Join("internal", "providers", "provider_registry.go"),
		filepath.Join("..", "..", "internal", "providers", "provider_registry.go"),
	)
	if !ok {
		return nil, nil
	}
	freeSrc, ok := readFirst(
		filepath.Join("internal", "providers", "freemodels.go"),
		filepath.Join("..", "..", "internal", "providers", "freemodels.go"),
	)
	if !ok {
		return nil, nil
	}
	return buildCatalogCards(landingCatalogCards, counts, parseRegistry(reg), parseFreeCatalogByProvider(freeSrc))
}
