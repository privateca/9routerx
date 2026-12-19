// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import "testing"

func TestYiyanWebLegacyAliases(t *testing.T) {
	for _, alias := range []string{"muse-web", "mweb"} {
		if got := ResolveAlias(alias); got != "yiyan-web" {
			t.Errorf("ResolveAlias(%q) = %q, want yiyan-web", alias, got)
		}
	}
	if _, ok := KnownProviders["yiyan-web"]; !ok {
		t.Fatal("yiyan-web is not registered")
	}
}
