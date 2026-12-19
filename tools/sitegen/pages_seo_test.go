// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// renderRealLanding renders index.html from the real repository data — the
// counts.json snapshot, the provider registry, the free catalog and
// wiki/faq.md — so these tests see the landing production publishes.
func renderRealLanding(t *testing.T) (string, heroStats) {
	t.Helper()
	stats, err := collectHeroStats(filepath.Join("..", "..", "wiki"))
	if err != nil {
		t.Fatalf("collectHeroStats: %v", err)
	}
	out, err := renderPage(nil, "yanstd888/9routerx", stats)
	if err != nil {
		t.Fatalf("renderPage: %v", err)
	}
	return string(out), stats
}

var ldJSONRE = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)

// The landing is the site root. Its canonical and og:url used to name
// readme.html, which told every crawler that the homepage was a duplicate of
// another page.
func TestLandingCanonicalIsSiteRoot(t *testing.T) {
	page, _ := renderRealLanding(t)
	for _, want := range []string{
		`<link rel="canonical" href="` + siteBaseURL + `" />`,
		`<meta property="og:url" content="` + siteBaseURL + `" />`,
		`<meta property="og:type" content="website" />`,
		`<meta name="twitter:card" content="summary_large_image" />`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("landing is missing %s", want)
		}
	}
	if regexp.MustCompile(`rel="canonical" href="[^"]*readme\.html"`).MatchString(page) {
		t.Error("landing canonical still points at readme.html")
	}
	if !strings.Contains(page, `<p class="hero-sub">`+html.EscapeString(canonicalSentence)+`</p>`) {
		t.Error("the hero does not carry the canonical sentence verbatim")
	}
}

// Every in-page link on the landing must land on an id the page renders. The
// old install button pointed at a section id that no longer existed.
func TestLandingAnchorsResolve(t *testing.T) {
	page, _ := renderRealLanding(t)
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(`\sid="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		ids[m[1]] = true
	}
	anchors := regexp.MustCompile(`href="#([^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(anchors) == 0 {
		t.Fatal("landing has no in-page links; the nav lost its anchors")
	}
	for _, m := range anchors {
		if !ids[m[1]] {
			t.Errorf("landing links to #%s, which no element on the page carries", m[1])
		}
	}
}

// The landing FAQPage must describe exactly the questions a reader sees, in
// the same order, with the same text.
func TestLandingFAQJSONLDMatchesVisibleFAQ(t *testing.T) {
	page, stats := renderRealLanding(t)
	if len(stats.FAQ) != len(landingFAQNumbers) {
		t.Fatalf("landing FAQ has %d entries, want %d (landingFAQNumbers)", len(stats.FAQ), len(landingFAQNumbers))
	}
	list := page[strings.Index(page, `<div class="faq-list">`):]
	list = list[:strings.Index(list, `<p class="landing-note">`)]
	var visible []string
	for _, m := range regexp.MustCompile(`<summary>(.*?)</summary>`).FindAllStringSubmatch(list, -1) {
		visible = append(visible, html.UnescapeString(m[1]))
	}

	blocks := ldJSONRE.FindAllStringSubmatch(page, -1)
	if len(blocks) != 1 {
		t.Fatalf("landing has %d JSON-LD blocks, want one @graph", len(blocks))
	}
	var doc struct {
		Graph []struct {
			Type       string `json:"@type"`
			MainEntity []struct {
				Name   string `json:"name"`
				Answer struct {
					Text string `json:"text"`
				} `json:"acceptedAnswer"`
			} `json:"mainEntity"`
		} `json:"@graph"`
	}
	if err := json.Unmarshal([]byte(blocks[0][1]), &doc); err != nil {
		t.Fatalf("landing JSON-LD is not valid JSON: %v", err)
	}
	var structured []string
	for _, node := range doc.Graph {
		if node.Type != "FAQPage" {
			continue
		}
		for _, q := range node.MainEntity {
			structured = append(structured, q.Name)
			if strings.Contains(q.Answer.Text, "<!--") || strings.Contains(q.Answer.Text, "](") {
				t.Errorf("%q: structured answer carries markup: %q", q.Name, q.Answer.Text)
			}
		}
	}
	if strings.Join(visible, "\n") != strings.Join(structured, "\n") {
		t.Errorf("visible FAQ and FAQPage disagree:\nvisible:    %q\nstructured: %q", visible, structured)
	}
}

// Every numbered question on faq.html must reach its FAQPage: the heading
// shape is the parser contract, and a heading that drifts from it would drop
// out of the structured data without any other test noticing.
func TestWikiFAQEveryVisibleQuestionInJSONLD(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "wiki", "faq.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, body := splitFrontmatter(string(src))
	h2 := regexp.MustCompile(`(?m)^##\s+(.+)$`).FindAllStringSubmatch(body, -1)
	raw := faqPageFromMarkdown(body)
	var doc struct {
		MainEntity []struct {
			Name   string `json:"name"`
			Answer struct {
				Text string `json:"text"`
			} `json:"acceptedAnswer"`
		} `json:"mainEntity"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("faq FAQPage is not valid JSON: %v", err)
	}
	if len(doc.MainEntity) != len(h2) {
		t.Fatalf("faq.md shows %d questions but its FAQPage carries %d; every H2 must be \"## <n>. <question>\"", len(h2), len(doc.MainEntity))
	}
	for _, q := range doc.MainEntity {
		for _, bad := range []string{"<!--", "-->", "](", "`"} {
			if strings.Contains(q.Answer.Text, bad) {
				t.Errorf("%q: structured answer carries %q: %q", q.Name, bad, q.Answer.Text)
			}
		}
	}
}

// Wiki pages carry their own link-preview metadata: a shared link previews the
// page that was shared, not the landing.
func TestWikiPagesCarryOpenGraph(t *testing.T) {
	root := t.TempDir()
	wiki := filepath.Join(root, "wiki")
	if err := os.MkdirAll(wiki, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(wiki, "providers.md"), "---\ntitle: Providers\n---\n# Providers\n\nThe catalog, explained.\n")
	writeFixture(t, filepath.Join(wiki, "guide.md"), "---\ntitle: Guide\ndescription: A hand-written description.\n---\n# Guide\n\nBody.\n")
	writeFixture(t, filepath.Join(wiki, "plain.md"), "---\ntitle: Plain\n---\n# Plain\n\nFirst <!-- GEN:PROVIDERCOUNT total -->400<!-- /GEN --> paragraph with a [link](api.md).\n\n## Next\n")
	out := filepath.Join(root, "out")
	if err := generateWiki(wiki, out, "yanstd888/9routerx"); err != nil {
		t.Fatalf("generateWiki: %v", err)
	}
	tests := []struct {
		slug        string
		description string
	}{
		{"providers", providersDescription()},
		{"guide", "A hand-written description."},
		{"plain", "First 400 paragraph with a link."},
	}
	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			page := readFile(t, filepath.Join(out, tt.slug+".html"))
			url := siteBaseURL + tt.slug + ".html"
			for _, want := range []string{
				`<link rel="canonical" href="` + url + `" />`,
				`<meta property="og:url" content="` + url + `" />`,
				`<meta property="og:type" content="article" />`,
				`<meta property="og:title" content="`,
				`<meta property="og:description" content="` + html.EscapeString(tt.description) + `" />`,
				`<meta name="description" content="` + html.EscapeString(tt.description) + `" />`,
				`<meta name="twitter:card" content="summary_large_image" />`,
				`<meta name="twitter:image" content="` + ogImageURL + `" />`,
			} {
				if !strings.Contains(page, want) {
					t.Errorf("%s.html is missing %s", tt.slug, want)
				}
			}
		})
	}
}

// No published page falls back to the generic "Read the 9RouterX guide to X"
// description: each has frontmatter, a hand-written entry, or a first
// paragraph.
func TestEveryWikiPageHasARealDescription(t *testing.T) {
	pages, err := loadWikiPagesForLLM(filepath.Join("..", "..", "wiki"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pages {
		d := describePage(p)
		if strings.HasPrefix(d, "Read the 9RouterX guide to ") {
			t.Errorf("%s has the generic fallback description", p.Slug)
		}
		if strings.Contains(d, "<!--") || len(d) > 200 {
			t.Errorf("%s description is not a clean meta description: %q", p.Slug, d)
		}
	}
}

// The sidebar table is the documentation's information architecture: every
// published page sits in exactly one group, and pages.yml pins the group count.
func TestSidebarNavCoversEveryWikiPage(t *testing.T) {
	if len(sidebarNav) != 8 {
		t.Errorf("sidebarNav has %d groups; pages.yml asserts 8 headings per page", len(sidebarNav))
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "wiki", "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no wiki pages found: %v", err)
	}
	published := map[string]bool{}
	for _, f := range files {
		published[wikiSlug(f)] = true
	}
	seen := map[string]int{}
	for _, g := range sidebarNav {
		if len(g.Slugs) == 0 {
			t.Errorf("sidebar group %q is empty and would render a bare heading", g.Label)
		}
		for _, slug := range g.Slugs {
			seen[slug]++
			if !published[slug] {
				t.Errorf("sidebar group %q lists %q, which no wiki page publishes", g.Label, slug)
			}
		}
	}
	for slug := range published {
		if seen[slug] != 1 {
			t.Errorf("wiki page %q appears %d times in sidebarNav, want exactly 1", slug, seen[slug])
		}
	}
}

// The provider cards name real registry entries in the category they claim.
// The previous landing listed Chutes AI as free tier and Gemini Web as
// keyless; both claims were false.
func TestLandingCatalogCardsMatchRegistry(t *testing.T) {
	counts, err := loadCatalogCounts()
	if err != nil || counts.Total == 0 {
		t.Fatalf("counts.json unreadable: %v", err)
	}
	cards, err := loadLandingCatalogCards(counts)
	if err != nil {
		t.Fatalf("loadLandingCatalogCards: %v", err)
	}
	if len(cards) != len(landingCatalogCards) {
		t.Fatalf("got %d cards, want %d", len(cards), len(landingCatalogCards))
	}
	for i, card := range cards {
		if len(card.Examples) != len(landingCatalogCards[i].Examples) {
			t.Errorf("%s: %d examples resolved, want %d", card.Label, len(card.Examples), len(landingCatalogCards[i].Examples))
		}
		if card.Count == 0 {
			t.Errorf("%s: count is zero", card.Label)
		}
		for _, name := range card.Examples {
			if name == "Chutes AI" || (card.Label == "Keyless models" && name == "Gemini Web") {
				t.Errorf("%s lists %s, which the catalog does not support", card.Label, name)
			}
		}
	}
}

func TestBuildCatalogCardsRejectsWrongExamples(t *testing.T) {
	registry := map[string]registryEntry{
		"chutes":     {ID: "chutes", Name: "Chutes AI", Category: "CategoryAPIKey"},
		"gemini-web": {ID: "gemini-web", Name: "Gemini Web", Category: "CategoryWebCookie"},
		"hidden":     {ID: "hidden", Name: "Hidden", Category: "CategoryFree", Hidden: true},
		"opencode":   {ID: "opencode", Name: "OpenCode Free", Category: "CategoryFree"},
	}
	free := map[string]freeProviderInfo{"opencode": {Models: 17, Keyless: 9}}
	tests := []struct {
		name    string
		spec    catalogCardSpec
		wantErr bool
	}{
		{"category mismatch", catalogCardSpec{Label: "Free", Categories: []string{"CategoryFree"}, Examples: []string{"chutes"}}, true},
		{"no free rows", catalogCardSpec{Label: "Free", NeedFreeRows: true, Examples: []string{"gemini-web"}}, true},
		{"not keyless", catalogCardSpec{Label: "Keyless", NeedKeyless: true, Examples: []string{"gemini-web"}}, true},
		{"hidden", catalogCardSpec{Label: "Free", Examples: []string{"hidden"}}, true},
		{"unknown id", catalogCardSpec{Label: "Free", Examples: []string{"nope"}}, true},
		{"valid", catalogCardSpec{Label: "Keyless", Categories: []string{"CategoryFree"}, NeedFreeRows: true, NeedKeyless: true, Examples: []string{"opencode"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.spec.Count = func(catalogCounts) int { return 1 }
			cards, err := buildCatalogCards([]catalogCardSpec{tt.spec}, catalogCounts{}, registry, free)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && cards[0].Examples[0] != "OpenCode Free" {
				t.Errorf("example name = %q, want the registry name", cards[0].Examples[0])
			}
		})
	}
}

// The landing's numbers are counts.json, the snapshot the GEN markers quote.
func TestLandingNumbersComeFromCounts(t *testing.T) {
	counts, err := loadCatalogCounts()
	if err != nil {
		t.Fatal(err)
	}
	page, stats := renderRealLanding(t)
	if stats.Providers != counts.Total || stats.FreeModels != counts.FreeModels || stats.Keyless != counts.Keyless || stats.ComboStrategies != counts.ComboStrategies {
		t.Errorf("hero stats %+v do not match counts.json %+v", stats, counts)
	}
	for _, n := range []int{counts.Total, counts.FreeModels, counts.Keyless, counts.ComboStrategies} {
		if want := "<dd>" + strconv.Itoa(n) + "</dd>"; !strings.Contains(page, want) {
			t.Errorf("landing does not render %s", want)
		}
	}
	if !strings.Contains(providersDescription(), strconv.Itoa(counts.Total)+" provider entries") {
		t.Errorf("providers description does not quote counts.json total: %q", providersDescription())
	}
}

// llms.txt and llms-full.txt are read by models: maintainer comments and GEN
// marker scaffolding must not reach them, while marker values and fenced code
// survive.
func TestLLMFilesCarryNoHTMLComments(t *testing.T) {
	root := t.TempDir()
	readme := filepath.Join(root, "README.md")
	wiki := filepath.Join(root, "wiki")
	assets := filepath.Join(root, "site")
	out := filepath.Join(root, "out")
	for _, dir := range []string{wiki, assets} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, readme, "# R\n\nIt has <!-- GEN:PROVIDERCOUNT total -->400<!-- /GEN --> entries.\n<!--\nmulti-line note\n-->\n```text\n<!-- GEN:PROVIDERCOUNT keyless -->24<!-- /GEN --> keyless\n```\n")
	writeFixture(t, filepath.Join(assets, "llms.txt"), "# 9RouterX\n<!-- verify against freemodels.go -->\n> intro\n")
	writeFixture(t, filepath.Join(wiki, "api.md"), "---\ntitle: API\n---\n# API\n\n<!-- GEN:COMP:x:y -->516<!-- /GEN --> body\n")
	if err := writeLLMFiles(readme, assets, wiki, out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"llms.txt", "llms-full.txt"} {
		body := readFile(t, filepath.Join(out, name))
		if strings.Contains(body, "<!--") || strings.Contains(body, "multi-line note") {
			t.Errorf("%s carries an HTML comment:\n%s", name, body)
		}
	}
	full := readFile(t, filepath.Join(out, "llms-full.txt"))
	for _, want := range []string{"It has 400 entries.", "24 keyless", "516 body"} {
		if !strings.Contains(full, want) {
			t.Errorf("llms-full.txt lost %q", want)
		}
	}
}

// The not-found page is noindex, uses root-absolute URLs (it is served for
// missing paths at any depth), and stays out of the sitemap.
func TestNotFoundPage(t *testing.T) {
	out := t.TempDir()
	if err := write404(out); err != nil {
		t.Fatal(err)
	}
	page := readFile(t, filepath.Join(out, notFoundPage))
	if !strings.Contains(page, `<meta name="robots" content="noindex" />`) {
		t.Error("404.html is indexable")
	}
	for _, m := range regexp.MustCompile(`(?:href|src)="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		if !strings.HasPrefix(m[1], "/9routerx/") && !strings.HasPrefix(m[1], "https://") && !strings.HasPrefix(m[1], "#") {
			t.Errorf("404.html uses relative URL %q; it breaks on a nested missing path", m[1])
		}
	}
	if err := writeCrawlFiles(out, time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readFile(t, filepath.Join(out, "sitemap.xml")), notFoundPage) {
		t.Error("sitemap lists 404.html")
	}
}

// Breadcrumbs are Home › Docs › Page; the hub itself stops at Docs.
func TestBreadcrumbSchema(t *testing.T) {
	var doc struct {
		Items []struct {
			Name string `json:"name"`
			Item string `json:"item"`
		} `json:"itemListElement"`
	}
	if err := json.Unmarshal(breadcrumbSchema(&page{Slug: "providers", Title: "Providers"}), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Items) != 3 || doc.Items[0].Item != siteBaseURL || doc.Items[1].Item != siteBaseURL+"docs.html" || doc.Items[2].Item != siteBaseURL+"providers.html" {
		t.Errorf("breadcrumb = %+v", doc.Items)
	}
	if err := json.Unmarshal(breadcrumbSchema(&page{Slug: docsHubSlug, Title: "Documentation"}), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Items) != 2 {
		t.Errorf("docs hub breadcrumb has %d items, want 2", len(doc.Items))
	}
}
