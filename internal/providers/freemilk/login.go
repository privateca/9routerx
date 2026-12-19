package freemilk

import (
	"context"
	"encoding/base64"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	APIBase        = "https://api.milq.ai"
	ChatBase       = "https://ai.milq.ai"
	GoogleTokenURL = "https://oauth2.googleapis.com/token"
	// Registrasi OAuth publik klien FreeMilk, disalin persis dari cli2api
	// constants.go v0.8.15. Redirect memakai custom scheme milik klien itu.
	GoogleClientID    = "311745113120-qptt8h4kcsb3p2tbd8bpg3n9etvjf3km.apps.googleusercontent.com"
	GoogleRedirectURI = "com.googleusercontent.apps.311745113120-qptt8h4kcsb3p2tbd8bpg3n9etvjf3km:/oauth2callback"
)

// ExchangeGoogle uses only the ID token returned for the FreeMilk client's
// OAuth registration. Google access and refresh tokens are never stored.
func (c Client) ExchangeGoogle(ctx context.Context, tokenURL string, form url.Values, device string) (Credential, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Credential{}, fmt.Errorf("prepare google exchange: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// Google's OAuth errors must stay Google's: Client.Do classifies every
	// non-2xx as a FreeMilk account error, which hid which host rejected us.
	resp, err := c.do(req)
	if err != nil {
		return Credential{}, fmt.Errorf("google exchange: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var result struct {
		Identity  string `json:"id_token"`
		Error     string `json:"error"`
		ErrorDesc string `json:"error_description"`
	}
	if err := json.UnmarshalRead(io.LimitReader(resp.Body, 1<<20), &result); err != nil {
		return Credential{}, errors.New("google identity unavailable")
	}
	if result.Identity == "" {
		if result.Error == "" && result.ErrorDesc == "" {
			return Credential{}, errors.New("google identity unavailable")
		}
		detail := firstNonEmpty(result.ErrorDesc, result.Error, "no identity token")
		if result.Error != "" && result.ErrorDesc != "" {
			detail = result.Error + ": " + detail
		}
		return Credential{}, fmt.Errorf("google token exchange [%s]: %s", urlHost(tokenURL), detail)
	}
	email, name := identityClaims(result.Identity)
	type userInfo struct {
		Email string `json:"email,omitempty"`
		Name  string `json:"name,omitempty"`
	}
	payload := struct {
		Token    string    `json:"identity_token"`
		UserInfo *userInfo `json:"user_info,omitempty"`
	}{Token: result.Identity}
	if email != "" || name != "" {
		payload.UserInfo = &userInfo{Email: email, Name: name}
	}
	cred, err := c.tokens(ctx, "/auth/google", Credential{DeviceID: device}, payload)
	if err != nil {
		return Credential{}, fmt.Errorf("freemilk sign in: %w", err)
	}
	if profile, err := c.Profile(ctx, cred); err == nil {
		cred.UserID, cred.Email, cred.Name = profile.ID, profile.Email, profile.Name
	}
	return cred, nil
}

// identityClaims mirrors cli2api: the ID token already came from Google over
// TLS, so the payload is read without signature verification. A malformed
// token yields empty claims instead of failing the login.
func identityClaims(idToken string) (email, name string) {
	parts := strings.Split(idToken, ".")
	if len(parts) < 2 {
		return "", ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ""
	}
	var claims struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil {
		return "", ""
	}
	return strings.TrimSpace(claims.Email), strings.TrimSpace(claims.Name)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func urlHost(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return u.Host
	}
	return raw
}
