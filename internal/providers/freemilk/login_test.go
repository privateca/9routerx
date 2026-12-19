package freemilk

import (
	"encoding/base64"
	json "encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func enableForTest(t *testing.T) {
	t.Helper()
	SetEnabled(true)
	t.Cleanup(func() { SetEnabled(false) })
}

func testIDToken(t *testing.T, claims map[string]string) string {
	t.Helper()
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`)) + "." +
		base64.RawURLEncoding.EncodeToString(payload) + "."
}

type loginPayload struct {
	Identity string `json:"identity_token"`
	UserInfo *struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	} `json:"user_info"`
}

func TestExchangeGoogleSendsIdentityClaims(t *testing.T) {
	enableForTest(t)
	jwt := testIDToken(t, map[string]string{"email": "a@b.c", "name": "Test"})
	var got loginPayload
	base := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/google":
			if err := json.UnmarshalRead(r.Body, &got); err != nil {
				t.Error(err)
			}
			io.WriteString(w, `{"access_token":"access"}`)
		case "/auth/me":
			io.WriteString(w, `{"id":"user","email":"a@b.c","name":"Test"}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer base.Close()
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"id_token":"`+jwt+`"}`)
	}))
	defer token.Close()
	client := Client{HTTP: base.Client(), BaseURL: base.URL}
	if _, err := client.ExchangeGoogle(t.Context(), token.URL, url.Values{}, "device"); err != nil {
		t.Fatal(err)
	}
	if got.Identity != jwt || got.UserInfo == nil || got.UserInfo.Email != "a@b.c" || got.UserInfo.Name != "Test" {
		t.Fatalf("payload = %+v", got)
	}
}

func TestExchangeGoogleOmitsEmptyUserInfo(t *testing.T) {
	enableForTest(t)
	jwt := testIDToken(t, map[string]string{})
	var got loginPayload
	base := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/google":
			if err := json.UnmarshalRead(r.Body, &got); err != nil {
				t.Error(err)
			}
			io.WriteString(w, `{"access_token":"access"}`)
		case "/auth/me":
			io.WriteString(w, `{"id":"user"}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer base.Close()
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"id_token":"`+jwt+`"}`)
	}))
	defer token.Close()
	client := Client{HTTP: base.Client(), BaseURL: base.URL}
	if _, err := client.ExchangeGoogle(t.Context(), token.URL, url.Values{}, "device"); err != nil {
		t.Fatal(err)
	}
	if got.Identity != jwt || got.UserInfo != nil {
		t.Fatalf("payload = %+v", got)
	}
}

func TestExchangeGoogleNamesTheGoogleRejecter(t *testing.T) {
	enableForTest(t)
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"error":"unauthorized_client","error_description":"client not allowed"}`)
	}))
	defer token.Close()
	base := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("milq must not be called after a Google rejection")
		http.NotFound(w, r)
	}))
	defer base.Close()
	client := Client{HTTP: base.Client(), BaseURL: base.URL}
	_, err := client.ExchangeGoogle(t.Context(), token.URL, url.Values{}, "device")
	if err == nil {
		t.Fatal("expected a Google rejection")
	}
	host := strings.TrimPrefix(token.URL, "http://")
	for _, want := range []string{host, "unauthorized_client"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "akses klien ditolak") {
		t.Errorf("Google rejection reported as a milq denial: %q", err)
	}
}

func TestExchangeGoogleNamesTheMilqRejecter(t *testing.T) {
	enableForTest(t)
	jwt := testIDToken(t, map[string]string{"email": "a@b.c"})
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"id_token":"`+jwt+`"}`)
	}))
	defer token.Close()
	base := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, "unsupported client")
	}))
	defer base.Close()
	client := Client{HTTP: base.Client(), BaseURL: base.URL}
	_, err := client.ExchangeGoogle(t.Context(), token.URL, url.Values{}, "device")
	if err == nil {
		t.Fatal("expected a milq rejection")
	}
	host := strings.TrimPrefix(base.URL, "http://")
	if !strings.Contains(err.Error(), "["+host+"]") || !strings.Contains(err.Error(), "akses klien ditolak") {
		t.Errorf("error %q does not name %s and keep the 403 message", err, host)
	}
}
