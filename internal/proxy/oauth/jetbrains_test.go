// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type jetBrainsRefreshRoundTrip func(*http.Request) (*http.Response, error)

func (f jetBrainsRefreshRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jetBrainsRefreshResponse(req *http.Request, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

func TestRefreshJetBrainsRenewsLicenseJWT(t *testing.T) {
	var tokenForm url.Values
	client := &http.Client{Transport: jetBrainsRefreshRoundTrip(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "oauth.account.jetbrains.com":
			raw, _ := io.ReadAll(r.Body)
			tokenForm, _ = url.ParseQuery(string(raw))
			return jetBrainsRefreshResponse(r, http.StatusOK, `{"access_token":"new-access","refresh_token":"new-refresh","id_token":"new-id","expires_in":3600}`), nil
		case "api.jetbrains.ai":
			if r.URL.Path == "/auth/jetbrains-jwt/license/obtain/grazie-lite" {
				return jetBrainsRefreshResponse(r, http.StatusOK, `{"license":{"licenseId":"L2"},"token":"JWT2"}`), nil
			}
		}
		return jetBrainsRefreshResponse(r, http.StatusNotFound, `{}`), nil
	})}

	res, err := refreshJetBrains(context.Background(), &Params{
		Client:               client,
		RefreshToken:         "old-refresh",
		ProviderSpecificData: map[string]string{"licenseId": "L1", "grazieJwt": "JWT1", "keep": "me"},
	})
	if err != nil {
		t.Fatalf("refreshJetBrains: %v", err)
	}
	if res.AccessToken != "new-access" || res.RefreshToken != "new-refresh" || res.ExpiresIn != 3600 {
		t.Fatalf("tokens = %+v", res)
	}
	if res.ProviderSpecificData["licenseId"] != "L2" || res.ProviderSpecificData["grazieJwt"] != "JWT2" || res.ProviderSpecificData["keep"] != "me" {
		t.Errorf("provider data = %v", res.ProviderSpecificData)
	}
	if tokenForm.Get("grant_type") != "refresh_token" || tokenForm.Get("client_id") != "junie-cli" || tokenForm.Get("refresh_token") != "old-refresh" {
		t.Errorf("token form = %v", tokenForm)
	}
	if tokenForm.Has("scope") {
		t.Errorf("refresh must not send scope: %v", tokenForm)
	}
}

func TestRefreshJetBrainsKeepsOldJWTWhenLicenseExchangeFails(t *testing.T) {
	client := &http.Client{Transport: jetBrainsRefreshRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "oauth.account.jetbrains.com" {
			return jetBrainsRefreshResponse(r, http.StatusOK, `{"access_token":"a","id_token":"id","expires_in":1}`), nil
		}
		return jetBrainsRefreshResponse(r, http.StatusInternalServerError, `{}`), nil
	})}
	res, err := refreshJetBrains(context.Background(), &Params{
		Client:               client,
		RefreshToken:         "old-refresh",
		ProviderSpecificData: map[string]string{"licenseId": "L1", "grazieJwt": "JWT1"},
	})
	if err != nil {
		t.Fatalf("refreshJetBrains: %v", err)
	}
	if res.RefreshToken != "old-refresh" {
		t.Errorf("refresh token = %q, want the old one", res.RefreshToken)
	}
	if res.ProviderSpecificData["licenseId"] != "L1" || res.ProviderSpecificData["grazieJwt"] != "JWT1" {
		t.Errorf("provider data = %v, want the old license", res.ProviderSpecificData)
	}
}
