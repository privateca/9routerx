// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"os"
	"regexp"
	"testing"
)

func TestReplaceCompetitorMarkers(t *testing.T) {
	stars := 12345
	data := competitorData{Competitors: map[string]competitorEntry{
		"acme": {
			Name:         "Acme",
			Stars:        &stars,
			StarsChecked: "2026-01-02",
			Checked:      "2026-01-02",
			Metrics:      map[string]string{"providers": "7"},
		},
	}}
	src := "<!-- GEN:COMP:acme:stars -->0<!-- /GEN --> " +
		"<!-- GEN:COMP:acme:providers -->0<!-- /GEN --> " +
		"<!-- GEN:COMP:acme:checked -->old<!-- /GEN --> " +
		"<!-- GEN:COMP:acme:starsChecked -->old<!-- /GEN -->"
	want := "<!-- GEN:COMP:acme:stars -->12,345<!-- /GEN --> " +
		"<!-- GEN:COMP:acme:providers -->7<!-- /GEN --> " +
		"<!-- GEN:COMP:acme:checked -->2026-01-02<!-- /GEN --> " +
		"<!-- GEN:COMP:acme:starsChecked -->2026-01-02<!-- /GEN -->"
	got, err := replaceCompetitorMarkers(src, data)
	if err != nil {
		t.Fatalf("replaceCompetitorMarkers: %v", err)
	}
	if got != want {
		t.Fatalf("replaceCompetitorMarkers = %q, want %q", got, want)
	}
}

func TestReplaceCompetitorMarkersUnknown(t *testing.T) {
	data := competitorData{Competitors: map[string]competitorEntry{"acme": {Name: "Acme"}}}
	if _, err := replaceCompetitorMarkers("<!-- GEN:COMP:acme:bogus -->0<!-- /GEN -->", data); err == nil {
		t.Fatal("unknown competitor metric was accepted")
	}
	if _, err := replaceCompetitorMarkers("<!-- GEN:COMP:ghost:stars -->0<!-- /GEN -->", data); err == nil {
		t.Fatal("unknown competitor was accepted")
	}
}

// TestPublishedCompetitorMarkersMatchData is the guard against a hand-edited
// table: every published GEN:COMP span must equal the dated snapshot.
func TestPublishedCompetitorMarkersMatchData(t *testing.T) {
	data := loadCompetitorData()
	docs := []string{repoPath(t, "README.md")}
	for _, pattern := range []string{"docs/diagrams/*.svg", "wiki/*.md", "docs/i18n/*/README.md"} {
		docs = append(docs, repoGlob(t, pattern)...)
	}
	seen := 0
	for _, doc := range docs {
		body, err := os.ReadFile(doc)
		if err != nil {
			t.Fatalf("read %s: %v", doc, err)
		}
		for _, m := range competitorPattern.FindAllStringSubmatch(string(body), -1) {
			seen++
			want, ok := data.value(m[1], m[2])
			if !ok {
				t.Errorf("%s: unknown competitor marker %s:%s", doc, m[1], m[2])
				continue
			}
			if m[3] != want {
				t.Errorf("%s: marker %s:%s = %q, want %q — regenerate with `go run ./tools/sitegen/providercount -write`", doc, m[1], m[2], m[3], want)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no GEN:COMP markers found in published docs")
	}
}

func TestCompetitorDataDates(t *testing.T) {
	data := loadCompetitorData()
	date := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	if !date.MatchString(data.Checked) {
		t.Errorf("checked = %q, want YYYY-MM-DD", data.Checked)
	}
	for slug, entry := range data.Competitors {
		if !date.MatchString(entry.Checked) {
			t.Errorf("%s: checked = %q, want YYYY-MM-DD", slug, entry.Checked)
		}
		if entry.Repo != "" && !date.MatchString(entry.StarsChecked) {
			t.Errorf("%s: starsChecked = %q, want YYYY-MM-DD", slug, entry.StarsChecked)
		}
	}
}
