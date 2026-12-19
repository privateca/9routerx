// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type jetBrainsRoundTrip func(*http.Request) (*http.Response, error)

func (f jetBrainsRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jetBrainsJSONResponse(req *http.Request, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

func TestObtainJetBrainsLicenseGrazieLite(t *testing.T) {
	var paths, auths []string
	client := &http.Client{Transport: jetBrainsRoundTrip(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		auths = append(auths, r.Header.Get("Authorization"))
		return jetBrainsJSONResponse(r, http.StatusOK, `{"license":{"licenseId":"L1"},"token":"JWT1"}`), nil
	})}

	license, jwt := ObtainJetBrainsLicense(context.Background(), client, "id-token")
	if license != "L1" || jwt != "JWT1" {
		t.Fatalf("license/jwt = %q/%q, want L1/JWT1", license, jwt)
	}
	if len(paths) != 1 || paths[0] != "/auth/jetbrains-jwt/license/obtain/grazie-lite" {
		t.Errorf("paths = %v", paths)
	}
	if auths[0] != "Bearer id-token" {
		t.Errorf("authorization = %q", auths[0])
	}
}

func TestObtainJetBrainsLicenseProvideAccessFallback(t *testing.T) {
	var paths []string
	var fallbackBody string
	client := &http.Client{Transport: jetBrainsRoundTrip(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/auth/jetbrains-jwt/license/obtain/grazie-lite":
			return jetBrainsJSONResponse(r, http.StatusOK, `{"license":{"licenseId":"L1"}}`), nil
		case "/auth/jetbrains-jwt/provide-access/license/v2":
			raw, _ := io.ReadAll(r.Body)
			fallbackBody = string(raw)
			return jetBrainsJSONResponse(r, http.StatusOK, `{"token":"JWT2"}`), nil
		}
		return jetBrainsJSONResponse(r, http.StatusNotFound, `{}`), nil
	})}

	license, jwt := ObtainJetBrainsLicense(context.Background(), client, "id-token")
	if license != "L1" || jwt != "JWT2" {
		t.Fatalf("license/jwt = %q/%q, want L1/JWT2", license, jwt)
	}
	if len(paths) != 2 || fallbackBody != `{"licenseId":"L1"}` {
		t.Errorf("paths = %v body = %q", paths, fallbackBody)
	}
}

func TestObtainJetBrainsLicenseFailureKeepsOAuthUsable(t *testing.T) {
	client := &http.Client{Transport: jetBrainsRoundTrip(func(r *http.Request) (*http.Response, error) {
		return jetBrainsJSONResponse(r, http.StatusUnauthorized, `{"error":"nope"}`), nil
	})}
	if license, jwt := ObtainJetBrainsLicense(context.Background(), client, "id-token"); license != "" || jwt != "" {
		t.Fatalf("license/jwt = %q/%q, want empty on rejection", license, jwt)
	}
	if license, jwt := ObtainJetBrainsLicense(context.Background(), client, "  "); license != "" || jwt != "" {
		t.Fatalf("empty id_token returned %q/%q", license, jwt)
	}
}
