// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"bytes"
	"fmt"
	"html/template"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// faqEntry is one "## N. Question" block of wiki/faq.md.
type faqEntry struct {
	Number   int
	Question string
	// AnswerMD is the markdown under the heading, GEN markers included.
	AnswerMD string
	// AnswerHTML is AnswerMD rendered for the page; AnswerText is the plain
	// text the FAQPage JSON-LD carries. Both come from AnswerMD, so the
	// visible answer and the structured one cannot disagree.
	AnswerHTML template.HTML
	AnswerText string
}

var htmlCommentRE = regexp.MustCompile(`(?s)<!--.*?-->`)

// stripHTMLComments removes HTML comments (GEN marker delimiters, editor
// notes) and keeps the text between them, so `<!-- GEN:X -->400<!-- /GEN -->`
// becomes `400`.
func stripHTMLComments(s string) string {
	return htmlCommentRE.ReplaceAllString(s, "")
}

// parseFAQEntries splits wiki/faq.md into its numbered entries. The heading
// shape is the parser contract faqPageFromMarkdown also uses; an entry with an
// empty question or answer is reported, not skipped.
func parseFAQEntries(md string) ([]faqEntry, error) {
	md = strings.ReplaceAll(md, "\r\n", "\n")
	matches := faqEntryHeadingRe.FindAllStringSubmatchIndex(md, -1)
	entries := make([]faqEntry, 0, len(matches))
	for i, m := range matches {
		n, err := strconv.Atoi(strings.TrimSpace(md[m[2]:m[3]]))
		if err != nil {
			return nil, fmt.Errorf("faq heading %q: %w", md[m[0]:m[1]], err)
		}
		end := len(md)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		e := faqEntry{
			Number:   n,
			Question: strings.TrimSpace(md[m[4]:m[5]]),
			AnswerMD: strings.TrimSpace(md[m[1]:end]),
		}
		if e.Question == "" || e.AnswerMD == "" {
			return nil, fmt.Errorf("faq entry %d has an empty question or answer", n)
		}
		e.AnswerText = plainFAQText(stripHTMLComments(e.AnswerMD))
		entries = append(entries, e)
	}
	return entries, nil
}

// landingFAQNumbers are the wiki/faq.md entries the landing shows, in the
// order they appear there. The landing FAQ and its FAQPage JSON-LD are both
// built from exactly these entries.
var landingFAQNumbers = []int{1, 2, 7, 10, 6, 11}

// selectFAQ returns the entries named by numbers, in that order. A missing
// number is an error: renumbering wiki/faq.md must not silently shrink the
// landing FAQ.
func selectFAQ(entries []faqEntry, numbers []int) ([]faqEntry, error) {
	byNumber := make(map[int]faqEntry, len(entries))
	for _, e := range entries {
		byNumber[e.Number] = e
	}
	out := make([]faqEntry, 0, len(numbers))
	for _, n := range numbers {
		e, ok := byNumber[n]
		if !ok {
			return nil, fmt.Errorf("landing FAQ wants wiki/faq.md entry %d, which does not exist", n)
		}
		html, err := renderFAQAnswer(e.AnswerMD)
		if err != nil {
			return nil, fmt.Errorf("render faq entry %d: %w", n, err)
		}
		e.AnswerHTML = html
		out = append(out, e)
	}
	return out, nil
}

// renderFAQAnswer renders one answer. Raw HTML is not allowed (the answers are
// prose); comments are stripped first so GEN markers leave only their value.
// Links to other wiki pages are already written as *.html and resolve from the
// landing, which sits in the same directory.
func renderFAQAnswer(md string) (template.HTML, error) {
	var buf bytes.Buffer
	if err := goldmark.New(goldmark.WithExtensions(extension.GFM)).Convert([]byte(stripHTMLComments(md)), &buf); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

// loadLandingFAQ reads wiki/faq.md and returns the landing subset. A missing
// file (fixture renders) yields nil.
func loadLandingFAQ(wikiDir string) ([]faqEntry, error) {
	src, ok := readFirst(filepath.Join(wikiDir, "faq.md"))
	if !ok {
		return nil, nil
	}
	_, body := splitFrontmatter(strings.ReplaceAll(string(src), "\r\n", "\n"))
	entries, err := parseFAQEntries(body)
	if err != nil {
		return nil, err
	}
	return selectFAQ(entries, landingFAQNumbers)
}

// faqPageNode is the FAQPage JSON-LD node for entries, or nil for none.
func faqPageNode(entries []faqEntry) map[string]any {
	if len(entries) == 0 {
		return nil
	}
	questions := make([]map[string]any, 0, len(entries))
	for _, e := range entries {
		questions = append(questions, map[string]any{
			"@type": "Question", "name": e.Question,
			"acceptedAnswer": map[string]any{"@type": "Answer", "text": e.AnswerText},
		})
	}
	return map[string]any{"@type": "FAQPage", "@id": siteBaseURL + "#faq", "mainEntity": questions}
}
