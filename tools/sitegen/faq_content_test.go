// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The GEO prompt set is only useful if the matching FAQ entries actually reach
// the FAQPage JSON-LD. Heading numbering is part of the parser contract, so a
// renamed or unnumbered entry would silently drop out.
func TestWikiFAQCarriesGeoPrompts(t *testing.T) {
	var md []byte
	var err error
	for _, path := range []string{"wiki/faq.md", "../../wiki/faq.md"} {
		if md, err = os.ReadFile(path); err == nil {
			break
		}
	}
	if err != nil {
		t.Fatalf("wiki/faq.md not found: %v", err)
	}

	raw := faqPageFromMarkdown(string(md))
	if raw == nil {
		t.Fatal("wiki/faq.md produced no FAQPage")
	}
	var page struct {
		MainEntity []struct {
			Name        string `json:"name"`
			AcceptedAns struct {
				Text string `json:"text"`
			} `json:"acceptedAnswer"`
		} `json:"mainEntity"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatalf("FAQPage is not valid JSON: %v", err)
	}

	answers := make(map[string]string, len(page.MainEntity))
	for _, q := range page.MainEntity {
		answers[q.Name] = q.AcceptedAns.Text
	}
	want := []string{
		"Is there a LiteLLM alternative written in Go?",
		"What is a good self-hosted LLM router?",
		"Is there a self-hosted OpenRouter alternative?",
		"Can I use a proxy for Claude Code with multiple providers?",
		"Which LLM router supports per-key budgets?",
		"How can I save tokens when using an LLM API?",
		"Router LLM gratis yang bisa self-host apa saja?",
		"Bagaimana cara menghemat token API LLM?",
	}
	for _, question := range want {
		answer, ok := answers[question]
		if !ok {
			t.Errorf("FAQPage is missing %q", question)
			continue
		}
		firstSentence := strings.SplitN(answer, ". ", 2)[0]
		if !strings.Contains(firstSentence, "9RouterX") {
			t.Errorf("%q: first sentence does not mention 9RouterX: %q", question, firstSentence)
		}
	}
}
