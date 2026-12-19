// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestHandleJetBrainsStartProxyRejectsUnissuedState(t *testing.T) {
	handler := NewOAuthHandler(nil)
	prevPort := jetbrainsLoopback.port
	jetbrainsLoopback.port = 0
	t.Cleanup(func() {
		jetbrainsLoopback.stop()
		jetbrainsLoopback.port = prevPort
	})

	q := url.Values{
		"app_port":      {"20130"},
		"state":         {"attacker-state"},
		"code_verifier": {"attacker-verifier"},
		"redirect_uri":  {jetbrainsRedirectURI},
	}
	rec := httptest.NewRecorder()
	handler.HandleJetBrainsStartProxy(rec, httptest.NewRequest(http.MethodGet, "/api/oauth/jetbrains/start-proxy?"+q.Encode(), nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 for an unissued state/verifier: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleJetBrainsStartProxyAcceptsIssuedState(t *testing.T) {
	handler := NewOAuthHandler(nil)
	prevPort := jetbrainsLoopback.port
	jetbrainsLoopback.port = 0
	t.Cleanup(func() {
		jetbrainsLoopback.stop()
		jetbrainsLoopback.port = prevPort
	})

	rememberIssuedPKCE("jb-issued", "jb-verifier")
	q := url.Values{
		"app_port":      {"20130"},
		"state":         {"jb-issued"},
		"code_verifier": {"jb-verifier"},
		"redirect_uri":  {jetbrainsRedirectURI},
	}
	rec := httptest.NewRecorder()
	handler.HandleJetBrainsStartProxy(rec, httptest.NewRequest(http.MethodGet, "/api/oauth/jetbrains/start-proxy?"+q.Encode(), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	sess, ok := jetbrainsLoopback.lookup("jb-issued")
	if !ok || sess.provider != "jetbrains" {
		t.Errorf("registered session = %+v, want provider jetbrains", sess)
	}
}

func TestCleanJetBrainsCode(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"abc", "abc"},
		{"  abc  ", "abc"},
		{"http://localhost:62345/?code=xyz&state=s", "xyz"},
		{"/?code=xyz", "xyz"},
		{"http://localhost:62345/", "http://localhost:62345/"},
		{"", ""},
	} {
		if got := cleanJetBrainsCode(tt.in); got != tt.want {
			t.Errorf("cleanJetBrainsCode(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
