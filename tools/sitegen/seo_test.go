// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestCrawlFiles(t *testing.T) {
	out := t.TempDir()
	for _, path := range []string{"index.html", "providers.html", "security.html", "tg/index.html", "404.html"} {
		if err := writeFile(filepath.Join(out, filepath.FromSlash(path)), []byte("<h1>Test</h1>")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeCrawlFiles(out, time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "sitemap.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc sitemapDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Entries) != 5 {
		t.Fatalf("sitemap entries = %d, want 5 (tg/index.html and 404.html are noindex and must be excluded)", len(doc.Entries))
	}
	root := false
	for _, entry := range doc.Entries {
		if !strings.HasPrefix(entry.Location, siteBaseURL) || entry.Lastmod != "2026-11-09" {
			t.Fatalf("invalid sitemap entry: %+v", entry)
		}
		if strings.Contains(entry.Location, "/tg") || strings.HasSuffix(entry.Location, "404.html") {
			t.Errorf("noindex page must not be in the sitemap: %s", entry.Location)
		}
		// The landing is listed at the root URL its canonical names, never
		// as the /index.html duplicate.
		if strings.HasSuffix(entry.Location, "index.html") {
			t.Errorf("sitemap lists the landing as %s, want the site root", entry.Location)
		}
		if entry.Location == siteBaseURL {
			root = true
			if entry.Priority != "1.0" {
				t.Errorf("site root priority = %s, want 1.0", entry.Priority)
			}
		}
	}
	if !root {
		t.Errorf("sitemap does not list the site root %s", siteBaseURL)
	}
	robots, err := os.ReadFile(filepath.Join(out, "robots.txt"))
	if err != nil {
		t.Fatal(err)
	}
	robotsStr := string(robots)
	// Every AI crawler is explicitly allowed, the wildcard is kept, and the
	// sitemap is advertised. Per-bot, not a blanket rule: a crawler folded into
	// "User-agent: *" cannot be audited later.
	for _, ua := range aiCrawlers {
		if !strings.Contains(robotsStr, "User-agent: "+ua+"\nAllow: /\n") {
			t.Errorf("robots.txt is missing an explicit allow for %s", ua)
		}
	}
	if strings.Contains(robotsStr, "Disallow: /") {
		t.Errorf("robots.txt must not disallow anything (intentional allow policy): %s", robotsStr)
	}
	if !strings.Contains(robotsStr, "User-agent: *\nAllow: /\n") {
		t.Errorf("robots.txt is missing the wildcard allow: %s", robotsStr)
	}
	if !strings.HasSuffix(robotsStr, "Sitemap: "+siteBaseURL+"sitemap.xml\n") {
		t.Errorf("robots.txt is missing the sitemap line: %s", robotsStr)
	}
}

func TestLLMFiles(t *testing.T) {
	root := t.TempDir()
	readme := filepath.Join(root, "README.md")
	wiki := filepath.Join(root, "wiki")
	assets := filepath.Join(root, "site")
	out := filepath.Join(root, "output")
	writeFixture(t, readme, "<div>\n# Readme\n</div>\n\n```html\n<h1>Keep code</h1>\n```\n")
	for path, body := range map[string]string{
		"index.md":   "---\r\ntitle: Wiki Home\r\n---\r\n# Home\r\n",
		"install.md": "---\ntitle: Install\norder: 2\nsection: Start\n---\n# Install\ninstall body",
		"api.md":     "---\ntitle: API\norder: 3\nsection: Start\n---\n# API\napi body",
	} {
		if err := os.MkdirAll(wiki, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, filepath.Join(wiki, path), body)
	}
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(assets, "llms.txt"), "# Context\n")
	if err := writeLLMFiles(readme, assets, wiki, out); err != nil {
		t.Fatal(err)
	}
	corpus := readFile(t, filepath.Join(out, "llms-full.txt"))
	if strings.Contains(corpus, "title: Wiki Home") || strings.Contains(corpus, "<div>") {
		t.Fatal("corpus contains frontmatter or a prose HTML wrapper")
	}
	if !strings.Contains(corpus, "<h1>Keep code</h1>") {
		t.Fatal("corpus changed a fenced code sample")
	}
	if strings.Index(corpus, "# Install") > strings.Index(corpus, "# API") {
		t.Fatal("corpus does not follow navigation order")
	}
	brief := readFile(t, filepath.Join(out, "llms.txt"))
	if !strings.Contains(brief, "install.html") || !strings.Contains(brief, "api.html") {
		t.Fatal("documentation map is incomplete")
	}
}

func TestCorpusInlineCode(t *testing.T) {
	src := "<p>Use `.changes/<pr-number>-<slug>.md` and ``<literal>`value``.</p>"
	want := "Use `.changes/<pr-number>-<slug>.md` and ``<literal>`value``."
	if got := cleanCorpus(src); got != want {
		t.Fatalf("corpus inline code = %q, want %q", got, want)
	}
}

func TestTruncateWordsKeepsValidUTF8(t *testing.T) {
	// No space to cut on: the byte budget lands inside a two-byte rune.
	got := truncateWords(strings.Repeat("é", 150), 101)
	if !utf8.ValidString(got) {
		t.Fatalf("truncateWords returned invalid UTF-8: %q", got)
	}
	if want := strings.Repeat("é", 50) + "…"; got != want {
		t.Fatalf("truncateWords = %q, want %q", got, want)
	}
}

// The landing carries one JSON-LD @graph: WebSite, Organization and
// SoftwareApplication always, and a FAQPage only when the page shows FAQ
// entries — built from those same entries, never from the README.
func TestStructuredData(t *testing.T) {
	body := []byte(`<h1 id="readme">Readme</h1><h2>Frequently Asked Questions (FAQ)</h2><details><summary>README only</summary><p>Not on the landing.</p></details>`)
	entries, err := parseFAQEntries("## 1. Can I use \"quotes\"?\nYes, with </script> escaped and `code`.\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		version string
		faq     []faqEntry
	}{{"9.9.9", entries}, {"", nil}} {
		output, err := renderPage(body, "yanstd888/9routerx", heroStats{Version: tc.version, FAQ: tc.faq})
		if err != nil {
			t.Fatal(err)
		}
		blocks := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`).FindAllSubmatch(output, -1)
		if len(blocks) != 1 {
			t.Fatalf("JSON-LD blocks = %d, want 1 @graph", len(blocks))
		}
		var doc struct {
			Graph []map[string]any `json:"@graph"`
		}
		if err := json.Unmarshal(blocks[0][1], &doc); err != nil {
			t.Fatalf("landing JSON-LD is not valid JSON: %v", err)
		}
		byType := map[string]map[string]any{}
		for _, node := range doc.Graph {
			byType[node["@type"].(string)] = node
		}
		for _, want := range []string{"WebSite", "Organization", "SoftwareApplication"} {
			if byType[want] == nil {
				t.Errorf("landing @graph has no %s node", want)
			}
		}
		software := byType["SoftwareApplication"]
		if tc.version == "" {
			if _, ok := software["softwareVersion"]; ok {
				t.Fatal("empty version was not omitted")
			}
		} else if software["softwareVersion"] != tc.version {
			t.Fatalf("version = %v, want %s", software["softwareVersion"], tc.version)
		}
		for _, field := range []string{"name", "applicationCategory", "operatingSystem", "offers", "description", "url"} {
			if _, ok := software[field]; !ok {
				t.Errorf("SoftwareApplication lacks %q", field)
			}
		}
		faq := byType["FAQPage"]
		if tc.faq == nil {
			if faq != nil {
				t.Fatal("FAQPage emitted for a landing that shows no FAQ")
			}
			continue
		}
		if faq == nil || len(faq["mainEntity"].([]any)) != 1 {
			t.Fatalf("invalid FAQ schema: %v", faq)
		}
		if strings.Contains(string(blocks[0][1]), "README only") {
			t.Error("landing FAQPage carries a README question the landing does not show")
		}
	}
}
