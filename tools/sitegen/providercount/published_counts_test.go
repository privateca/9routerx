// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func publishedMarkerValues(c counts) map[string]string {
	return map[string]string{
		"total":           strconv.Itoa(c.Total),
		"apikey":          strconv.Itoa(c.APIKey),
		"oauth":           strconv.Itoa(c.OAuth),
		"freeTier":        strconv.Itoa(c.FreeTier),
		"free":            strconv.Itoa(c.Free),
		"freeAll":         strconv.Itoa(c.FreeTier + c.Free),
		"webCookie":       strconv.Itoa(c.WebCookie),
		"sponsorship":     strconv.Itoa(c.Sponsorship),
		"freeModels":      strconv.Itoa(c.FreeModels),
		"freeProviders":   strconv.Itoa(c.FreeProviders),
		"keyless":         strconv.Itoa(c.Keyless),
		"buildTargets":    strconv.Itoa(c.BuildTargets),
		"mcpTools":        strconv.Itoa(c.MCPTools),
		"comboStrategies": strconv.Itoa(c.ComboStrategies),
		"version":         readVersion(),
	}
}

func repoPath(t *testing.T, rel string) string {
	t.Helper()
	for _, path := range []string{rel, "../../" + rel, "../../../" + rel} {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	t.Fatalf("%s not found from the current directory", rel)
	return ""
}

func repoGlob(t *testing.T, pattern string) []string {
	t.Helper()
	for _, prefix := range []string{"", "../../", "../../../"} {
		if matches, _ := filepath.Glob(prefix + pattern); len(matches) > 0 {
			return matches
		}
	}
	t.Fatalf("no files match %s", pattern)
	return nil
}

// publishedClaim is one numeric claim that must agree with the registry. The
// regexp has one capture group per entry in keys.
type publishedClaim struct {
	re   *regexp.Regexp
	keys []string
	skip func(string, []int) bool
}

func competitorTail(s string, m []int) bool {
	end := m[len(m)-1]
	tail := s[end:min(end+40, len(s))]
	return strings.Contains(tail, "per its") ||
		strings.Contains(tail, "per their") ||
		strings.Contains(tail, "per the")
}

func competitorRouting(s string, m []int) bool {
	prefix := s[max(0, m[0]-240):m[0]]
	return strings.Contains(prefix, "OmniRoute") ||
		strings.Contains(prefix, "LiteLLM") ||
		strings.Contains(prefix, "OpenRouter")
}

func markerSplitsNumber(s string, start, end int) bool {
	isDigit := func(b byte) bool { return b >= '0' && b <= '9' }
	if start > 0 {
		if isDigit(s[start-1]) {
			return true
		}
		if s[start-1] == ',' && start > 1 && isDigit(s[start-2]) {
			return true
		}
	}
	return end < len(s) && isDigit(s[end])
}

var publishedClaims = []publishedClaim{
	// Provider total.
	{re: regexp.MustCompile(`\b(\d+)\s+total providers`), keys: []string{"total"}},
	{re: regexp.MustCompile(`\b(\d+)\s+providers total`), keys: []string{"total"}},
	{re: regexp.MustCompile(`\b(\d+)\s+AI providers`), keys: []string{"total"}},
	{re: regexp.MustCompile(`\b(\d+)\s+built-in (?:provider )?entries`), keys: []string{"total"}},
	{re: regexp.MustCompile(`\b(\d+)\s+(?:built-in )?registry entries`), keys: []string{"total"}},
	{re: regexp.MustCompile(`\b(\d+)\s+penyedia AI`), keys: []string{"total"}},
	{re: regexp.MustCompile(`\b(\d+)\s+の AI プロバイダー`), keys: []string{"total"}},
	{re: regexp.MustCompile(`\b(\d+)\s+个 AI 提供商`), keys: []string{"total"}},

	// Free catalog.
	{re: regexp.MustCompile(`\b(\d+)\s+free models`), keys: []string{"freeModels"}, skip: competitorTail},
	{re: regexp.MustCompile(`\b(\d+)\s+model gratis`), keys: []string{"freeModels"}},
	{re: regexp.MustCompile(`\b(\d+)\s+の無料モデル`), keys: []string{"freeModels"}},
	{re: regexp.MustCompile(`\b(\d+)\s+个免费模型`), keys: []string{"freeModels"}},
	{re: regexp.MustCompile(`(\d+)\s+across (\d+)\s+providers \((\d+)\s+[Kk]eyless\)`), keys: []string{"freeModels", "freeProviders", "keyless"}},
	{re: regexp.MustCompile(`(\d+)\s+free models across (\d+)\s+providers`), keys: []string{"freeModels", "freeProviders"}},
	{re: regexp.MustCompile(`(\d+)\s+providers \((\d+)\s+[Kk]eyless\)`), keys: []string{"freeProviders", "keyless"}},

	// Category counts.
	{re: regexp.MustCompile(`\b(\d+)\s+free(?:,|\))`), keys: []string{"freeAll"}},
	{re: regexp.MustCompile(`\b(\d+)\s+free(?:-tier)?\s+providers`), keys: []string{"freeAll"}},
	{re: regexp.MustCompile(`\b(\d+)\s+[Kk]eyless`), keys: []string{"keyless"}},
	{re: regexp.MustCompile(`\b(\d+)\s+cataloged keyless models`), keys: []string{"keyless"}},
	{re: regexp.MustCompile(`\b(\d+)\s+(?:di antaranya )?tanpa kunci`), keys: []string{"keyless"}},
	{re: regexp.MustCompile(`うち (\d+)\s+はキー不要`), keys: []string{"keyless"}},
	{re: regexp.MustCompile(`其中 (\d+)\s+个无需密钥`), keys: []string{"keyless"}},
	{re: regexp.MustCompile(`\b(\d+)\s+OAuth`), keys: []string{"oauth"}},
	{re: regexp.MustCompile(`\b(\d+)\s+API[- ]key`), keys: []string{"apikey"}},
	{re: regexp.MustCompile(`\b(\d+)\s+API category`), keys: []string{"apikey"}},
	{re: regexp.MustCompile(`\b(\d+)\s+web[- ]cookie`), keys: []string{"webCookie"}},
	{re: regexp.MustCompile(`\b(\d+)\s+Web Cookie`), keys: []string{"webCookie"}},

	// Dashboard and binary counts.
	{re: regexp.MustCompile(`\b(\d+)\s+combo strategies`), keys: []string{"comboStrategies"}},
	{re: regexp.MustCompile(`\b(\d+)\s+routing strategies`), keys: []string{"comboStrategies"}, skip: competitorRouting},
	{re: regexp.MustCompile(`\b(\d+)\s+MCP (?:server )?tools`), keys: []string{"mcpTools"}},
	{re: regexp.MustCompile(`\b(\d+)\s+Build Targets`), keys: []string{"buildTargets"}},
	{re: regexp.MustCompile(`\b(\d+)\s+Platforms`), keys: []string{"buildTargets"}},
	{re: regexp.MustCompile(`\b(\d+)\s+OS/arch targets`), keys: []string{"buildTargets"}},
}

// TestPublishedCountsMatchSource keeps every published surface on the same
// numbers: marker spans must equal the live registry, and unmarked prose must
// not restate a catalog number. The npm description and llms.txt are checked by
// their own generators below because they are plain strings without markers.
func TestPublishedCountsMatchSource(t *testing.T) {
	c := collect()
	values := publishedMarkerValues(c)
	pages := []string{
		repoPath(t, "README.md"),
		repoPath(t, "docs/diagrams/readme-hero.svg"),
		repoPath(t, "CITATION.cff"),
	}
	pages = append(pages, repoGlob(t, "wiki/*.md")...)
	pages = append(pages, repoGlob(t, "docs/i18n/*/README.md")...)

	for _, page := range pages {
		data, err := os.ReadFile(page)
		if err != nil {
			t.Fatalf("read %s: %v", page, err)
		}
		body := string(data)
		for _, m := range markerPattern.FindAllStringSubmatch(body, -1) {
			key := m[1]
			if key == "" {
				key = "total"
			}
			want, ok := values[key]
			if !ok {
				t.Errorf("%s: unknown marker field %q", page, key)
				continue
			}
			if m[2] != want {
				t.Errorf("%s: marker %s = %s, want %s — regenerate with `go run ./tools/sitegen/providercount -write`", page, key, m[2], want)
			}
		}
		for _, m := range markerPattern.FindAllStringSubmatchIndex(body, -1) {
			if markerSplitsNumber(body, m[0], m[1]) {
				line := strings.Count(body[:m[0]], "\n") + 1
				t.Errorf("%s:%d: marker is embedded in a larger number — move it so only the catalog value is wrapped", page, line)
			}
		}

		scanned := markerPattern.ReplaceAllString(body, "")
		if strings.HasSuffix(page, ".svg") {
			scanned = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(scanned, " ")
		}
		// Markdown emphasis between a number and its unit (**24** Keyless) must
		// not hide an unmarked claim from the patterns below.
		scanned = strings.NewReplacer("*", "", "`", "").Replace(scanned)
		for _, claim := range publishedClaims {
			for _, m := range claim.re.FindAllStringSubmatchIndex(scanned, -1) {
				if claim.skip != nil && claim.skip(scanned, m) {
					continue
				}
				for i, key := range claim.keys {
					got := scanned[m[2*(i+1)]:m[2*(i+1)+1]]
					if want := values[key]; got != want {
						line := strings.Count(scanned[:m[0]], "\n") + 1
						t.Errorf("%s:%d: %s = %s, want %s from the registry", page, line, key, got, want)
					}
				}
			}
		}
	}
}

// TestLLMsTxtClaimsMatchSource covers site/llms.txt, which is plain text for
// models and therefore carries no HTML markers. Rendering with the live counts
// must be a no-op, and every known claim must be present.
func TestLLMsTxtClaimsMatchSource(t *testing.T) {
	data, rel := readFirst(t, []string{"../../site/llms.txt", "../../../site/llms.txt", "site/llms.txt"})
	src := string(data)
	for _, claim := range llmsClaims {
		if !claim.re.MatchString(src) {
			t.Errorf("%s: expected claim %s is missing", rel, claim.re)
		}
	}
	if got := renderLLMsTxt(src, collect()); got != src {
		t.Errorf("%s: catalog claims do not match the registry — regenerate with `go run ./tools/sitegen/providercount -write`", rel)
	}
}

func TestDerivedProjectCounts(t *testing.T) {
	c := collect()
	if c.BuildTargets < 2 {
		t.Errorf("buildTargets = %d, want at least 2", c.BuildTargets)
	}
	if c.MCPTools < 2 {
		t.Errorf("mcpTools = %d, want at least 2", c.MCPTools)
	}
	if c.ComboStrategies < 2 {
		t.Errorf("comboStrategies = %d, want at least 2", c.ComboStrategies)
	}
	if readVersion() == "" {
		t.Error("VERSION is empty")
	}
}
