// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import "testing"

func TestQoderTeamUsesCNAccountAndAPIHosts(t *testing.T) {
	if got := qoderLoginURL("qoder-team"); got != "https://qoder.com.cn/device/selectAccounts" {
		t.Errorf("qoderLoginURL(qoder-team) = %q", got)
	}
	if got := qoderOpenAPIBase("qoder-team"); got != "https://openapi.qoder.com.cn" {
		t.Errorf("qoderOpenAPIBase(qoder-team) = %q", got)
	}
}

func TestQoderOrgIdentity(t *testing.T) {
	tests := []struct {
		name string
		ui   map[string]any
		id   string
		org  string
	}{
		{name: "top level", ui: map[string]any{"organization_id": "org-1", "organization_name": "Acme"}, id: "org-1", org: "Acme"},
		{name: "numeric id", ui: map[string]any{"orgId": float64(42)}, id: "42"},
		{name: "nested", ui: map[string]any{"organization": map[string]any{"id": "org-2", "name": "Beta"}}, id: "org-2", org: "Beta"},
		{name: "personal", ui: map[string]any{"email": "user@example.com"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, org := qoderOrgIdentity(tt.ui)
			if id != tt.id || org != tt.org {
				t.Errorf("qoderOrgIdentity() = (%q, %q), want (%q, %q)", id, org, tt.id, tt.org)
			}
		})
	}
}

func TestApplyQoderTeamIdentity(t *testing.T) {
	team := deviceTokens{
		name:  "Ada",
		email: "ada@example.com",
		extra: map[string]any{"orgId": "org-1", "orgName": "Acme"},
	}
	applyQoderTeamIdentity("qoder-team", &team)
	if team.email != "ada@example.com (Acme)" || team.name != "Ada · Acme" {
		t.Fatalf("first pass = (%q, %q)", team.email, team.name)
	}
	applyQoderTeamIdentity("qoder-team", &team)
	if team.email != "ada@example.com (Acme)" || team.name != "Ada · Acme" {
		t.Fatalf("second pass duplicated the label: (%q, %q)", team.email, team.name)
	}

	personal := deviceTokens{name: "Ada", email: "ada@example.com", extra: map[string]any{"orgId": "org-1"}}
	applyQoderTeamIdentity("qoder-cn", &personal)
	if personal.email != "ada@example.com" || personal.name != "Ada" {
		t.Fatalf("qoder-cn was mutated: (%q, %q)", personal.email, personal.name)
	}

	unlabeled := deviceTokens{name: "Ada", email: "ada@example.com", extra: map[string]any{}}
	applyQoderTeamIdentity("qoder-team", &unlabeled)
	if unlabeled.email != "ada@example.com" || unlabeled.name != "Ada" {
		t.Fatalf("empty organization mutated the row: (%q, %q)", unlabeled.email, unlabeled.name)
	}
}
