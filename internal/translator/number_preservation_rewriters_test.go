// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package translator

import (
	"strings"
	"testing"
)

// The remaining body rewriters re-marshal the whole request, so they must
// decode through unmarshalNumbered like the repair/squeeze passes: a plain
// decode rounds integers above 2^53 elsewhere in the body (trace/span IDs,
// tool arguments) through float64. Each case carries bigID in a field the
// rewriter does not touch and asserts the exact numeric form survives, so a
// re-encode as a JSON string would fail too.

func TestApplyGeminiSafetySettingsPreservesLargeIntegers(t *testing.T) {
	body := []byte(`{"contents":[],"trace":{"span_id":` + bigID + `}}`)
	out, err := ApplyGeminiSafetySettings(body)
	if err != nil {
		t.Fatalf("ApplyGeminiSafetySettings error: %v", err)
	}
	if !strings.Contains(string(out), `"safetySettings"`) {
		t.Fatalf("safetySettings not added: %s", out)
	}
	if !strings.Contains(string(out), `"span_id":`+bigID) {
		t.Fatalf("large integer lost precision: %s", out)
	}
}

func TestDedupeToolsDeepSeekPreservesLargeIntegers(t *testing.T) {
	body := []byte(`{"tools":[{"name":"lookup"},{"name":"lookup"}],"trace":{"span_id":` + bigID + `}}`)
	out := DedupeToolsDeepSeek(body, "deepseek-chat")
	if strings.Count(string(out), `"lookup"`) != 1 {
		t.Fatalf("duplicate tool not dropped: %s", out)
	}
	if !strings.Contains(string(out), `"span_id":`+bigID) {
		t.Fatalf("large integer lost precision: %s", out)
	}
}

func TestHardenAntigravityRequestPreservesLargeIntegersAndCaps(t *testing.T) {
	t.Run("blacklist strip and maxOutputTokens cap", func(t *testing.T) {
		body := []byte(`{"thinking":{},"generationConfig":{"maxOutputTokens":999999},"trace":{"span_id":` + bigID + `}}`)
		out := hardenAntigravityRequest(body)
		if strings.Contains(string(out), `"thinking"`) {
			t.Fatalf("blacklisted field not stripped: %s", out)
		}
		if !strings.Contains(string(out), `"maxOutputTokens":64000`) {
			t.Fatalf("maxOutputTokens not capped at 64000: %s", out)
		}
		if !strings.Contains(string(out), `"span_id":`+bigID) {
			t.Fatalf("large integer lost precision: %s", out)
		}
	})

	t.Run("thinkingBudget headroom still applied", func(t *testing.T) {
		body := []byte(`{"generationConfig":{"maxOutputTokens":100,"thinkingConfig":{"thinkingBudget":5000}},"trace":{"span_id":` + bigID + `}}`)
		out := hardenAntigravityRequest(body)
		// 5000 + thinkingHeadroomTokens (8192) = 13192.
		if !strings.Contains(string(out), `"maxOutputTokens":13192`) {
			t.Fatalf("maxOutputTokens not raised above thinkingBudget: %s", out)
		}
		if !strings.Contains(string(out), `"span_id":`+bigID) {
			t.Fatalf("large integer lost precision: %s", out)
		}
	})
}

func TestStripThoughtSignaturesPreservesLargeIntegers(t *testing.T) {
	body := []byte(`{"contents":[{"parts":[{"thoughtSignature":"sig"}]}],"trace":{"span_id":` + bigID + `}}`)
	out := StripThoughtSignatures(body)
	if strings.Contains(string(out), "thoughtSignature") {
		t.Fatalf("thoughtSignature not stripped: %s", out)
	}
	if !strings.Contains(string(out), `"span_id":`+bigID) {
		t.Fatalf("large integer lost precision: %s", out)
	}
}

func TestReplaceThoughtSignaturesPreservesLargeIntegers(t *testing.T) {
	body := []byte(`{"contents":[{"parts":[{"thoughtSignature":"sig"}]}],"trace":{"span_id":` + bigID + `}}`)
	out := ReplaceThoughtSignatures(body, "replacement")
	if !strings.Contains(string(out), `"thoughtSignature":"replacement"`) {
		t.Fatalf("thoughtSignature not replaced: %s", out)
	}
	if !strings.Contains(string(out), `"span_id":`+bigID) {
		t.Fatalf("large integer lost precision: %s", out)
	}
}
