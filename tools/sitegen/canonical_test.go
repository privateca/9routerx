// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func canonicalRepoFile(t *testing.T, rel string) string {
	t.Helper()
	for _, path := range []string{rel, "../../" + rel} {
		if b, err := os.ReadFile(path); err == nil {
			return string(b)
		}
	}
	t.Fatalf("%s not found from the current directory", rel)
	return ""
}

// The definition sentence is copied into hand-maintained files outside the
// generator, so a single edit can silently desynchronise them. Every copy must
// be byte-identical to canonicalSentence.
func TestCanonicalDefinitionIsIdentical(t *testing.T) {
	if words := len(strings.Fields(canonicalSentence)); words > 30 {
		t.Fatalf("canonical sentence is %d words, the brief caps it at 30", words)
	}

	locations := map[string]string{
		"README.md":                         canonicalSentence,
		"CITATION.cff":                      "abstract: " + canonicalSentence,
		"Dockerfile":                        `org.opencontainers.image.description="` + canonicalSentence + `"`,
		".github/workflows/npm-publish.yml": `description: "` + canonicalSentence,
	}
	for rel, want := range locations {
		if got := canonicalRepoFile(t, rel); !strings.Contains(got, want) {
			t.Errorf("%s does not contain the canonical sentence verbatim", rel)
		}
	}

	var llmsLine string
	for _, line := range strings.Split(canonicalRepoFile(t, "site/llms.txt"), "\n") {
		if strings.HasPrefix(line, "> ") {
			llmsLine = strings.TrimPrefix(line, "> ")
			break
		}
	}
	if !strings.HasPrefix(llmsLine, canonicalSentence) {
		t.Errorf("site/llms.txt intro line = %q, want it to start with the canonical sentence", llmsLine)
	}

	if n := strings.Count(pageTemplate, "{{ .Canonical }}"); n != 4 {
		t.Errorf("pageTemplate uses {{ .Canonical }} %d times, want 4 (description, og, twitter, hero)", n)
	}
	page, err := renderPage([]byte("# Test\n"), "owner/repo", heroStats{})
	if err != nil {
		t.Fatalf("renderPage: %v", err)
	}
	if !strings.Contains(string(page), canonicalSentence) {
		t.Error("rendered landing page does not carry the canonical sentence")
	}

	var schema map[string]any
	if err := json.Unmarshal(softwareSchema("test"), &schema); err != nil {
		t.Fatalf("softwareSchema is not valid JSON: %v", err)
	}
	if schema["description"] != canonicalSentence {
		t.Errorf("SoftwareApplication.description = %v, want the canonical sentence", schema["description"])
	}
}
