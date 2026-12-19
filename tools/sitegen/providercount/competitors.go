// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
)

// competitorEntry is one row of data/competitors.json. Stars is a pointer so a
// project without a comparable public repository can say "unknown" instead of
// publishing a made-up number; metrics holds only figures with a stated source.
type competitorEntry struct {
	Name           string            `json:"name"`
	Repo           string            `json:"repo"`
	URL            string            `json:"url"`
	Stars          *int              `json:"stars"`
	StarsChecked   string            `json:"starsChecked"`
	Checked        string            `json:"checked"`
	CatalogChecked string            `json:"catalogChecked"`
	Metrics        map[string]string `json:"metrics"`
	Sources        map[string]string `json:"sources"`
	Note           string            `json:"note"`
}

type competitorData struct {
	StarsChecked string                     `json:"starsChecked"`
	Checked      string                     `json:"checked"`
	Competitors  map[string]competitorEntry `json:"competitors"`
}

// competitorPattern is the second generated-marker family: the project name is
// part of the key because one file compares several projects.
var competitorPattern = regexp.MustCompile(`<!-- GEN:COMP:([a-z0-9-]+):([A-Za-z]+) -->(.*?)<!-- /GEN -->`)

func loadCompetitorData() competitorData {
	var data competitorData
	raw := readRepoFile("data/competitors.json", "../../data/competitors.json", "../../../data/competitors.json")
	if err := json.Unmarshal(raw, &data); err != nil {
		panic(fmt.Sprintf("parse data/competitors.json: %v", err))
	}
	if len(data.Competitors) == 0 {
		panic("data/competitors.json has no competitors")
	}
	return data
}

func commaInt(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func (d competitorData) value(name, field string) (string, bool) {
	entry, ok := d.Competitors[name]
	if !ok {
		return "", false
	}
	switch field {
	case "name":
		return entry.Name, true
	case "repo":
		return entry.Repo, true
	case "url":
		return entry.URL, true
	case "checked":
		return entry.Checked, true
	case "starsChecked":
		return entry.StarsChecked, true
	case "catalogChecked":
		return entry.CatalogChecked, true
	case "stars":
		if entry.Stars == nil {
			return "TODO", true
		}
		return commaInt(*entry.Stars), true
	}
	value, ok := entry.Metrics[field]
	return value, ok
}

// replaceCompetitorMarkers fills the competitor spans. It is deliberately
// separate from replaceMarkers: provider counts are computed from this repo,
// competitor figures come from a dated snapshot that a scheduled job refreshes.
func replaceCompetitorMarkers(src string, data competitorData) (string, error) {
	var failure error
	out := competitorPattern.ReplaceAllStringFunc(src, func(match string) string {
		parts := competitorPattern.FindStringSubmatch(match)
		value, ok := data.value(parts[1], parts[2])
		if !ok {
			failure = fmt.Errorf("unknown competitor marker %q for %q", parts[2], parts[1])
			return match
		}
		return "<!-- GEN:COMP:" + parts[1] + ":" + parts[2] + " -->" + value + "<!-- /GEN -->"
	})
	return out, failure
}
