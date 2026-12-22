// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const siteBaseURL = "https://9routerx.yanstd.dev/"

// canonicalSentence is the one-line definition of 9RouterX. It is repeated
// verbatim in README.md, CITATION.cff, Dockerfile, site/llms.txt, the npm
// package description and the generated site metadata; canonical_test.go keeps
// every copy identical. It deliberately says "hundreds of providers" instead of
// a count that would go stale between releases.
const canonicalSentence = "9RouterX is a self-hosted LLM gateway and token saver in a single Go binary that routes Claude Code, Cursor and Codex across hundreds of providers with automatic failover."

// siteCounts is the counts.json snapshot read once at start-up. The
// descriptions below quote it rather than a second line scan, so the
// generated metadata says the same number the docs' GEN markers say.
var siteCounts, _ = loadCatalogCounts()

// gatewayDescription is the long-form tagline with derived catalog counts.
// The provider and free-model counts come from counts.json so the copy can
// never advertise a stale number.
func gatewayDescription() string {
	return fmt.Sprintf(
		"9RouterX is a single-binary local AI gateway in Go. One endpoint for Claude Code, Codex, Cursor and any OpenAI-compatible CLI: %d provider entries, %d free models, automatic fallback and a token-saver suite.",
		siteCounts.Total, siteCounts.FreeModels)
}

// providersDescription is the providers page description with derived counts.
func providersDescription() string {
	return fmt.Sprintf(
		"Explore %d provider entries and %d free models across %d providers, with authentication requirements explained.",
		siteCounts.Total, siteCounts.FreeModels, siteCounts.FreeProviders)
}

// pageDescriptions is the hand-written meta description per wiki page. A
// `description:` frontmatter key wins over this map; a page in neither gets
// its first prose paragraph (see describePage), never a generic template.
var pageDescriptions = map[string]string{
	"installation":          "Install 9RouterX through npm, release binaries or GHCR and configure its background service.",
	"client-setup":          "Connect Claude Code, Cursor, Codex, Cline and other clients to the authenticated local gateway.",
	"api":                   "Use the OpenAI-compatible, Anthropic-compatible, MCP and A2A gateway endpoints.",
	"mcp":                   "Enable the built-in MCP server with ROUTERX_MCP_TOKEN and connect agents over stdio or HTTP.",
	"migration":             "Move an existing 9Router installation to 9RouterX while preserving its compatible SQLite data.",
	"dashboard":             "Manage provider connections, API keys, combos and request analytics from the embedded dashboard.",
	"providers":             providersDescription(),
	"combos":                "Group models into routing combos with fallback, round-robin, sticky, capacity and fusion strategies.",
	"security":              "Protect the local gateway with API key authentication, session controls and credential safeguards.",
	"token-saver":           "Configure RTK compression and per-tool filters to reduce tool-output token consumption.",
	"settings":              "Configure gateway behavior, authentication, display preferences and diagnostic retention.",
	"usage-analytics":       "Inspect request usage, costs, cache activity and compression analytics by time window.",
	"cli":                   "Run 9RouterX daemon, status, restart, log and update commands from the terminal.",
	"architecture":          "Understand the Go gateway architecture, provider isolation and subscription-to-free fallback routing.",
	"database":              "Understand SQLite storage, DATA_DIR paths and compatibility with the original 9Router database.",
	"parity":                "Review the feature parity and compatibility boundaries of the native Go port.",
	"advanced-features":     "Configure advanced gateway integrations including tunnels, web executors and webhooks.",
	"operations":            "Operate the gateway with deployment, monitoring, backup and troubleshooting procedures.",
	"governance":            "Control per-key budgets, request limits, IP allowlists and other gateway governance policies.",
	"contributing":          "Contribute changes using the repository's development, test and review conventions.",
	"screenshots":           "View dashboard screenshots showing the provider, routing and analytics interfaces.",
	"team":                  "Read the project ownership and contributor acknowledgments for 9RouterX.",
	"benchmark":             "How the 9RouterX gateway benchmark is run: a local mock upstream, fixed concurrency levels, streaming and non-streaming modes, and the published results.",
	"comparison":            "How 9RouterX relates to 9Router and OmniRoute: runtime, install footprint, catalog size and features, with sources and check dates.",
	"compliance":            "Which 9RouterX provider lanes are official APIs, published free tiers or browser sessions, and the risk each one carries.",
	"deploy-docker":         "Run 9RouterX from the GHCR container image: port 20128, HOST=0.0.0.0 for published ports, one data volume, docker compose and upgrades.",
	"deploy-render-vps":     "Deploy 9RouterX on a VPS or Render as a single static binary, then expose the gateway on port 20128 to your tools over a tunnel.",
	"failover-rate-limits":  "What 9RouterX does on a 429 or provider error: combo fallback to the next candidate, a four-state circuit breaker and rate-limit windows.",
	"faq":                   "Short answers about 9RouterX: what it is, cost, client support, key storage, budgets, failover, deployment and security.",
	"free-models":           "The 9RouterX free-model catalog: free tiers by provider, which models are keyless, and what keyless does and does not mean.",
	"reversible-compaction": "How 9RouterX parks large tool outputs in a recall store behind a marker the model can expand again, so compression never loses context.",
	"vs-9router":            "9RouterX vs 9Router: a native Go binary with an embedded dashboard against the original Node.js project, compared in plain terms.",
	"vs-litellm":            "9RouterX vs LiteLLM: a single Go binary with a built-in dashboard against a Python SDK and proxy server, and when to pick each.",
	"vs-omniroute":          "9RouterX vs OmniRoute: a small single binary against a larger provider catalog, compared on scale, weight and features.",
	"vs-openrouter":         "9RouterX vs OpenRouter: software you run yourself against a hosted cloud service, compared on keys, data and billing.",
}

// metaDescriptionLimit is where a derived description is cut. Search snippets
// show roughly 155–160 characters.
const metaDescriptionLimit = 158

func describePage(p *page) string {
	if p.Description != "" {
		return p.Description
	}
	if description := pageDescriptions[p.Slug]; description != "" {
		return description
	}
	if lead := firstParagraph(p.Text); lead != "" {
		return truncateWords(lead, metaDescriptionLimit)
	}
	return "Read the 9RouterX guide to " + html.UnescapeString(p.Title) + "."
}

// firstParagraph returns the first prose paragraph of a markdown body as plain
// text: headings, fences, tables, lists, block HTML and blockquotes are
// skipped, and inline markup is flattened the way the FAQ answers are.
func firstParagraph(md string) string {
	var para []string
	inFence := false
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			if len(para) > 0 {
				break
			}
			continue
		}
		if inFence {
			continue
		}
		if trimmed == "" || isBlockLine(trimmed) {
			if len(para) > 0 {
				break
			}
			continue
		}
		para = append(para, trimmed)
	}
	return plainFAQText(stripHTMLComments(strings.Join(para, " ")))
}

func isBlockLine(line string) bool {
	for _, prefix := range []string{"#", "|", "- ", "* ", "> ", "<", "!["} {
		if strings.HasPrefix(line, prefix) {
			// An inline HTML comment at the start of a line (a GEN marker)
			// is still prose.
			return !strings.HasPrefix(line, "<!--")
		}
	}
	return false
}

// truncateWords cuts s at a word boundary at or before limit bytes, adding an
// ellipsis when anything was dropped.
func truncateWords(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := strings.LastIndex(s[:limit], " ")
	if cut <= 0 {
		cut = limit
		// Never split a multi-byte rune: a CJK title or an unbroken URL has no
		// space to cut on, and half a rune is invalid UTF-8 in the meta tag.
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
	}
	return strings.TrimRight(s[:cut], " ,;:") + "…"
}

// loadWikiPagesForLLM reads every wiki page with the same slug, nav section
// and order the published site uses.
func loadWikiPagesForLLM(wikiDir string) ([]*page, error) {
	entries, err := filepath.Glob(filepath.Join(wikiDir, "*.md"))
	if err != nil {
		return nil, err
	}
	var pages []*page
	for _, entry := range entries {
		src, err := os.ReadFile(entry)
		if err != nil {
			return nil, err
		}
		fm, body := splitFrontmatter(strings.ReplaceAll(string(src), "\r\n", "\n"))
		slug := wikiSlug(entry)
		title := fm.Title
		if title == "" {
			title = firstHeading(body)
		}
		if title == "" {
			title = slug
		}
		pages = append(pages, &page{Slug: slug, Title: title, Description: fm.Description, Order: fm.Order, Section: fm.Section, Text: body})
	}
	applySidebarNav(pages)
	sort.SliceStable(pages, func(i, j int) bool {
		if pages[i].Order != pages[j].Order {
			return pages[i].Order < pages[j].Order
		}
		return pages[i].Slug < pages[j].Slug
	})
	return pages, nil
}

func writeLLMFiles(readmePath, assetsDir, wikiDir, outDir string) error {
	readme, err := os.ReadFile(readmePath)
	if err != nil {
		return err
	}
	pages, err := loadWikiPagesForLLM(wikiDir)
	if err != nil {
		return err
	}
	var corpus strings.Builder
	corpus.WriteString("# 9RouterX README\n\n" + cleanCorpus(string(readme)) + "\n\n")
	intro, err := os.ReadFile(filepath.Join(assetsDir, "llms.txt"))
	if err != nil {
		return err
	}
	var brief strings.Builder
	// site/llms.txt carries editor notes and GEN markers as HTML comments;
	// they are instructions for maintainers, not content for a model.
	brief.WriteString(strings.TrimRight(stripHTMLComments(strings.ReplaceAll(string(intro), "\r\n", "\n")), "\n"))
	brief.WriteString("\n\n## Documentation Map\n")
	for _, group := range groupBySection(pages) {
		if group.Label != "" {
			brief.WriteString("\n### " + group.Label + "\n\n")
		} else {
			brief.WriteString("\n")
		}
		for _, p := range group.Pages {
			brief.WriteString("- [" + html.UnescapeString(p.Title) + "](" + siteBaseURL + p.Slug + ".html): " + describePage(p) + "\n")
			corpus.WriteString("# " + html.UnescapeString(p.Title) + "\n\n" + cleanCorpus(p.Text) + "\n\n")
		}
	}
	if err := writeFile(filepath.Join(outDir, "llms-full.txt"), []byte(corpus.String())); err != nil {
		return err
	}
	return writeFile(filepath.Join(outDir, "llms.txt"), []byte(brief.String()))
}

var faqDetails = regexp.MustCompile(`(?s)<details>\s*<summary>(.*?)</summary>(.*?)</details>`)
var inlineMarkdown = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
var lastVerifiedRe = regexp.MustCompile(`Last verified:[^\d\n]*(\d{4}-\d{2}-\d{2})`)
var faqHeading = regexp.MustCompile(`(?s)<h2(?:\s[^>]*)?>.*?</h2>`)

// faqSchema builds the FAQPage for the rendered README: the <details> blocks
// under its "Frequently Asked Questions (FAQ)" H2. readme.html shows that
// section, so the schema describes text the page really carries. Returns nil
// when the README has no such section.
func faqSchema(body string) json.RawMessage {
	headings := faqHeading.FindAllStringIndex(body, -1)
	start, end := -1, len(body)
	for i, heading := range headings {
		if plainFAQText(body[heading[0]:heading[1]]) != "Frequently Asked Questions (FAQ)" {
			continue
		}
		start = heading[1]
		if i+1 < len(headings) {
			end = headings[i+1][0]
		}
		break
	}
	if start < 0 {
		return nil
	}
	body = body[start:end]
	var questions []map[string]any
	for _, match := range faqDetails.FindAllStringSubmatch(body, -1) {
		question := plainFAQText(match[1])
		answer := plainFAQText(match[2])
		if question == "" || answer == "" {
			continue
		}
		questions = append(questions, map[string]any{
			"@type": "Question", "name": question,
			"acceptedAnswer": map[string]any{"@type": "Answer", "text": answer},
		})
	}
	if len(questions) == 0 {
		return nil
	}
	data, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@type": "FAQPage", "mainEntity": questions})
	return data
}

func plainFAQText(src string) string {
	src = html.UnescapeString(corpusTag.ReplaceAllString(src, ""))
	src = inlineMarkdown.ReplaceAllString(src, "$1")
	src = strings.ReplaceAll(strings.ReplaceAll(src, "**", ""), "`", "")
	return strings.Join(strings.Fields(src), " ")
}

// Structured-data identities. Every node that refers to the project or its
// publisher points at these @ids, so a crawler merges them into one entity
// instead of reading three unrelated "9RouterX" objects.
const (
	websiteID      = siteBaseURL + "#website"
	organizationID = siteBaseURL + "#organization"
	softwareID     = siteBaseURL + "#software"
	repoURL        = "https://github.com/yanstd888/9routerx"
	npmURL         = "https://www.npmjs.com/package/9routerx"
	logoURL        = siteBaseURL + "android-chrome-512x512.png"
)

func authorNode() map[string]any {
	return map[string]any{"@type": "Person", "name": "Muhammad Dian", "url": "https://yanstd.dev/"}
}

func softwareApplicationNode(version string) map[string]any {
	data := map[string]any{
		"@type": "SoftwareApplication", "@id": softwareID, "name": "9RouterX",
		"applicationCategory": "DeveloperApplication", "operatingSystem": "Linux, macOS, Windows",
		"description": canonicalSentence,
		"url":         siteBaseURL, "downloadUrl": repoURL + "/releases",
		"sameAs":    []string{repoURL, npmURL},
		"image":     ogImageURL,
		"author":    authorNode(),
		"publisher": map[string]any{"@id": organizationID},
		"offers":    map[string]any{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
		"license":   "https://opensource.org/licenses/MIT",
		"keywords": []string{
			"ai router", "llm gateway", "local ai gateway", "token saver",
			"claude code proxy", "codex proxy", "cursor proxy", "opencode",
			"openai-compatible", "free ai api", "keyless llm", "automatic fallback",
			"golang", "single binary", "mcp server", "a2a", "semantic cache",
		},
	}
	if version != "" {
		data["softwareVersion"] = version
	}
	return data
}

// softwareSchema is the SoftwareApplication node as a standalone JSON-LD
// document (canonical_test.go reads its description).
func softwareSchema(version string) json.RawMessage {
	node := softwareApplicationNode(version)
	node["@context"] = "https://schema.org"
	encoded, _ := json.Marshal(node)
	return encoded
}

func organizationNode() map[string]any {
	return map[string]any{
		"@type": "Organization", "@id": organizationID, "name": "9RouterX",
		"url":    siteBaseURL,
		"logo":   map[string]any{"@type": "ImageObject", "url": logoURL},
		"sameAs": []string{repoURL, npmURL},
	}
}

func websiteNode() map[string]any {
	return map[string]any{
		"@type": "WebSite", "@id": websiteID, "name": "9RouterX",
		"url": siteBaseURL, "description": canonicalSentence, "inLanguage": "en",
		"publisher": map[string]any{"@id": organizationID},
	}
}

// landingGraph is the landing page's single JSON-LD document: WebSite,
// Organization and SoftwareApplication, plus a FAQPage built from exactly the
// questions the landing shows.
func landingGraph(version string, faq []faqEntry) json.RawMessage {
	nodes := []any{websiteNode(), organizationNode(), softwareApplicationNode(version)}
	if node := faqPageNode(faq); node != nil {
		nodes = append(nodes, node)
	}
	data, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": nodes})
	return data
}

// breadcrumbSchema is Home › Docs › Page (Home › Docs for the hub itself).
func breadcrumbSchema(p *page) json.RawMessage {
	items := []map[string]any{
		{"@type": "ListItem", "position": 1, "name": "9RouterX", "item": siteBaseURL},
		{"@type": "ListItem", "position": 2, "name": "Docs", "item": siteBaseURL + docsHubSlug + ".html"},
	}
	if p.Slug != docsHubSlug {
		items = append(items, map[string]any{"@type": "ListItem", "position": 3, "name": html.UnescapeString(p.Title), "item": siteBaseURL + p.Slug + ".html"})
	}
	data, _ := json.Marshal(map[string]any{
		"@context": "https://schema.org", "@type": "BreadcrumbList",
		"itemListElement": items,
	})
	return data
}

// techArticleSchema describes one wiki page as a TechArticle. Practical.md
// asks for TechArticle on docs pages: it is the schema that says "this is
// technical documentation", which SoftwareApplication (the landing) does not.
// author is the same Person the landing's SoftwareApplication declares, and
// publisher is the landing's Organization.
func techArticleSchema(p *page) json.RawMessage {
	builtAt := time.Now().UTC().Format(time.RFC3339)
	// A page that publishes a verification date says so with "Last verified:
	// YYYY-MM-DD"; reuse it so the structured data cannot outrun the visible
	// claim. Pages without one keep the build time.
	modifiedAt := builtAt
	if m := lastVerifiedRe.FindStringSubmatch(p.Text); m != nil {
		modifiedAt = m[1] + "T00:00:00Z"
	}
	data, _ := json.Marshal(map[string]any{
		"@context":      "https://schema.org",
		"@type":         "TechArticle",
		"headline":      html.UnescapeString(p.Title),
		"description":   p.Description,
		"url":           siteBaseURL + p.Slug + ".html",
		"datePublished": builtAt,
		"dateModified":  modifiedAt,
		"inLanguage":    "en",
		"image":         ogImageURL,
		"isPartOf":      map[string]any{"@id": websiteID},
		"about":         map[string]any{"@id": softwareID},
		"author":        authorNode(),
		"publisher":     map[string]any{"@type": "Organization", "@id": organizationID, "name": "9RouterX", "url": siteBaseURL, "logo": map[string]any{"@type": "ImageObject", "url": logoURL}},
	})
	return data
}

// faqEntryHeadingRe matches a wiki FAQ entry heading: "## 3. How is it
// different…". Group 1 is the number, group 2 the question.
var faqEntryHeadingRe = regexp.MustCompile(`(?m)^##\s+(\d+)\.\s+(.+)$`)

// faqPageFromMarkdown builds the FAQPage for faq.html from the same entries
// the page shows: every "## N. Question" heading plus the text under it. The
// answer is plain text — GEN marker comments, markdown links and code ticks are
// flattened, so the structured data never carries internal markup. Returns nil
// when the page has no such entries.
func faqPageFromMarkdown(md string) json.RawMessage {
	entries, err := parseFAQEntries(md)
	if err != nil || len(entries) == 0 {
		return nil
	}
	node := faqPageNode(entries)
	delete(node, "@id")
	node["@context"] = "https://schema.org"
	data, _ := json.Marshal(node)
	return data
}

var corpusTag = regexp.MustCompile(`<[^>]+>`)

// genMarkerRE matches the GEN marker comments providercount and the
// competitor refresher maintain (`<!-- GEN:PROVIDERCOUNT total -->`,
// `<!-- GEN:COMP:x:y -->`, `<!-- /GEN -->`).
var genMarkerRE = regexp.MustCompile(`<!--\s*/?GEN(?::[^>]*?)?\s*-->`)

// cleanCorpus keeps code examples verbatim while removing prose-only HTML
// wrappers and HTML comments (GEN markers keep their value; editor notes and
// multi-line comments disappear).
func cleanCorpus(src string) string {
	var lines []string
	fence := ""
	inComment := false
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if !inComment && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")) {
			mark := trimmed[:3]
			if fence == "" {
				fence = mark
			} else if fence == mark {
				fence = ""
			}
			lines = append(lines, line)
			continue
		}
		if fence != "" {
			// Code stays verbatim except for generator scaffolding: a GEN
			// marker inside a fenced diagram is not part of the code.
			lines = append(lines, genMarkerRE.ReplaceAllString(line, ""))
			continue
		}
		line, inComment = dropComments(line, inComment)
		if inComment && strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, cleanCorpusLine(line))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// dropComments removes HTML comments from one line, carrying an unterminated
// comment over to the next line.
func dropComments(line string, inComment bool) (string, bool) {
	var out strings.Builder
	for line != "" {
		if inComment {
			end := strings.Index(line, "-->")
			if end < 0 {
				return out.String(), true
			}
			line = line[end+3:]
			inComment = false
			continue
		}
		start := strings.Index(line, "<!--")
		if start < 0 {
			out.WriteString(line)
			break
		}
		out.WriteString(line[:start])
		line = line[start+4:]
		inComment = true
	}
	return out.String(), inComment
}

func cleanCorpusLine(line string) string {
	var out strings.Builder
	for len(line) > 0 {
		start := strings.IndexByte(line, '`')
		if start < 0 {
			out.WriteString(html.UnescapeString(corpusTag.ReplaceAllString(line, "")))
			break
		}
		out.WriteString(html.UnescapeString(corpusTag.ReplaceAllString(line[:start], "")))
		count := 1
		for start+count < len(line) && line[start+count] == '`' {
			count++
		}
		marker := line[start : start+count]
		end := strings.Index(line[start+count:], marker)
		if end < 0 {
			out.WriteString(line[start:])
			break
		}
		end += start + 2*count
		out.WriteString(line[start:end])
		line = line[end:]
	}
	return out.String()
}

type sitemapEntry struct {
	Location string `xml:"loc"`
	Lastmod  string `xml:"lastmod"`
	Priority string `xml:"priority"`
}

type sitemapDocument struct {
	XMLName xml.Name       `xml:"urlset"`
	XMLNS   string         `xml:"xmlns,attr"`
	Entries []sitemapEntry `xml:"url"`
}

// unlistedPages are published but never belong in a sitemap: the Telegram
// redirects and the 404 page all carry meta robots noindex, and a sitemap is a
// list of indexable URLs.
var unlistedPages = map[string]bool{"tg.html": true, "tg/index.html": true, notFoundPage: true}

// sitemapLocation is the URL a published file is canonical at. The landing is
// the site root, not /index.html: that is the URL its canonical tag names, and
// a sitemap that lists the other spelling asks a crawler to index a duplicate.
func sitemapLocation(path string) string {
	if path == "index.html" {
		return siteBaseURL
	}
	return siteBaseURL + path
}

// indexNowKeyFile is the public IndexNow key served at /<key>.txt.
const indexNowKeyFile = "e4ea216d1f3f5f6f122225b53b303e49.txt"

func writeCrawlFiles(outDir string, builtAt time.Time) error {
	var paths []string
	if err := filepath.WalkDir(outDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".html") {
			rel, err := filepath.Rel(outDir, path)
			if err != nil {
				return err
			}
			slash := filepath.ToSlash(rel)
			if unlistedPages[slash] {
				return nil
			}
			paths = append(paths, slash)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("list sitemap pages: %w", err)
	}
	paths = append(paths, "llms.txt", "llms-full.txt")
	sort.Strings(paths)
	doc := sitemapDocument{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, path := range paths {
		priority := "0.8"
		switch path {
		case "index.html":
			priority = "1.0"
		case "docs.html", "installation.html", "client-setup.html", "providers.html", "token-saver.html":
			priority = "0.9"
		}
		doc.Entries = append(doc.Entries, sitemapEntry{
			Location: sitemapLocation(path),
			Lastmod:  builtAt.UTC().Format("2006-01-02"), Priority: priority,
		})
	}
	data, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(outDir, "sitemap.xml"), append([]byte(xml.Header), data...)); err != nil {
		return err
	}
	return writeFile(filepath.Join(outDir, "robots.txt"), []byte(robotsTxt()))
}

// aiCrawlers are the AI/LLM crawlers the site intentionally allows. AEO is the
// point of this site, so every one is an explicit Allow, not a wildcard: a
// blanket "AI bot" rule hides that each crawler has a different consequence (a
// search crawler feeds citations, a training crawler does not), and the
// practical.md guidance is to decide per documented agent.
//
// Names verified against the vendors' published crawler docs; keep this list in
// step with them rather than adding guessed user-agents.
//
// Note: GitHub Pages publishes this file at /9routerx/robots.txt, and crawlers
// only read robots.txt at the host root. It documents the policy; making it
// effective needs a robots.txt in the yanstd888.github.io repository.
var aiCrawlers = []string{
	"GPTBot",            // OpenAI training/general
	"OAI-SearchBot",     // OpenAI search index
	"ChatGPT-User",      // OpenAI user-initiated fetch
	"ClaudeBot",         // Anthropic general
	"Claude-SearchBot",  // Anthropic search
	"Claude-User",       // Anthropic user-initiated
	"PerplexityBot",     // Perplexity index
	"Perplexity-User",   // Perplexity user-initiated
	"Google-Extended",   // Google Gemini/Vertex training controls
	"CCBot",             // Common Crawl
	"Applebot-Extended", // Apple AI
	"Bytespider",        // ByteDance
}

// robotsTxt renders robots.txt: every AI crawler explicitly allowed, then the
// wildcard, then the sitemap. The comment records that the allow is a decision,
// so a future reader does not "tighten" it by reflex.
func robotsTxt() string {
	var b strings.Builder
	b.WriteString("# AI crawlers: intentional allow (AEO decision, see docs/GEO-PROMPTS.md)\n")
	for _, ua := range aiCrawlers {
		b.WriteString("User-agent: " + ua + "\nAllow: /\n")
	}
	b.WriteString("User-agent: *\nAllow: /\n")
	b.WriteString("Sitemap: " + siteBaseURL + "sitemap.xml\n")
	return b.String()
}
