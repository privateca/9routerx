// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"path/filepath"
	"strings"
)

// docsHubSlug is where wiki/index.md publishes. Its natural slug, "index",
// belongs to the landing page, so the wiki home is published as the docs hub
// instead of being dropped.
const docsHubSlug = "docs"

// wikiSlug is the published slug of a wiki source file.
func wikiSlug(path string) string {
	slug := strings.TrimSuffix(filepath.Base(path), ".md")
	if strings.EqualFold(slug, "index") {
		return docsHubSlug
	}
	return slug
}

// navGroup is one sidebar section and the pages it lists, in order.
type navGroup struct {
	Label string
	Slugs []string
}

// sidebarNav is the documentation's information architecture: one place that
// decides which section a page sits in and where. It overrides the
// frontmatter section/order so the sidebar, llms.txt and the docs hub all read
// the same map; TestSidebarNavCoversEveryWikiPage fails when a wiki page is
// missing from it or listed twice. pages.yml asserts the number of groups.
var sidebarNav = []navGroup{
	{"Start here", []string{"docs", "installation", "client-setup", "migration", "faq"}},
	{"Core concepts", []string{"architecture", "failover-rate-limits", "token-saver", "reversible-compaction"}},
	{"Models & routing", []string{"providers", "free-models", "combos", "compliance"}},
	{"Configuration", []string{"dashboard", "settings", "security", "governance", "mcp"}},
	{"Deploy & operate", []string{"deploy-docker", "deploy-render-vps", "operations", "usage-analytics", "database"}},
	{"Reference", []string{"api", "cli", "parity", "advanced-features", "screenshots"}},
	{"Comparisons", []string{"comparison", "vs-litellm", "vs-openrouter", "vs-omniroute", "vs-9router", "benchmark"}},
	{"Project", []string{"contributing", "team"}},
}

// applySidebarNav stamps every page named in sidebarNav with its group label
// and a position that sorts groups in table order. Pages the table does not
// name keep their frontmatter values (test fixtures rely on that).
func applySidebarNav(pages []*page) {
	type slot struct {
		label string
		order int
	}
	slots := map[string]slot{}
	for g, group := range sidebarNav {
		for i, slug := range group.Slugs {
			slots[slug] = slot{label: group.Label, order: 1000 + g*100 + i}
		}
	}
	for _, p := range pages {
		if s, ok := slots[p.Slug]; ok {
			p.Section = s.label
			p.Order = s.order
		}
	}
}
