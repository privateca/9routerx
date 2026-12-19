package providers

import "testing"

// glm-plan is an extra entrance for holders of a GLM plan credential; it must
// land on the zcode lane. The plain glm apikey entrance must not move.
func TestGlmPlanAliasTargetsZcode(t *testing.T) {
	if got := ResolveAlias("glm-plan"); got != "zcode" {
		t.Errorf("ResolveAlias(glm-plan) = %q, want zcode", got)
	}
	if got := ResolveAlias("glm"); got != "glm" {
		t.Errorf("ResolveAlias(glm) = %q, want glm (apikey entrance must not shift)", got)
	}
}
