// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import (
	"context"
	json "encoding/json/v2"
	"io"
	"net/http"
	"strings"
	"time"
)

// JetBrains AI (Grazie) endpoint and public OAuth client constants, ported from
// the xrouter registry (open-sse/providers/registry/jetbrains.js). The client is
// a public PKCE client: there is no secret.
const (
	JetBrainsAIBaseURL        = "https://api.jetbrains.ai"
	JetBrainsInferenceURL     = JetBrainsAIBaseURL + "/user/v5/llm/openai/v1/chat/completions"
	JetBrainsModelsURL        = JetBrainsAIBaseURL + "/user/v5/llm/openai/v1/models"
	JetBrainsOAuthClientID    = "junie-cli"
	JetBrainsAuthorizeURL     = "https://junie.jetbrains.com/cli-auth"
	JetBrainsTokenURL         = "https://oauth.account.jetbrains.com/oauth2/token"
	JetBrainsScope            = "offline_access openid jb-authn-service"
	JetBrainsLoopbackPort     = 62345
	JetBrainsLoopbackRedirect = "http://localhost:62345"
)

// ObtainJetBrainsLicense exchanges a JetBrains id_token for the Grazie Lite
// license JWT used by the inference lane. A failure is swallowed (empty values)
// exactly like the reference: the OAuth tokens are still valid, the connection
// can still be refreshed, and the dashboard shows the missing JWT rather than a
// failed login.
func ObtainJetBrainsLicense(ctx context.Context, client *http.Client, idToken string) (licenseID, grazieJWT string) {
	if strings.TrimSpace(idToken) == "" {
		return "", ""
	}
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	post := func(path, body string) ([]byte, bool) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, JetBrainsAIBaseURL+path, strings.NewReader(body))
		if err != nil {
			return nil, false
		}
		req.Header.Set("Authorization", "Bearer "+idToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return nil, false
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, false
		}
		out, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if err != nil {
			return nil, false
		}
		return out, true
	}

	lite, ok := post("/auth/jetbrains-jwt/license/obtain/grazie-lite", "{}")
	if !ok {
		return "", ""
	}
	var liteRes struct {
		License struct {
			LicenseID string `json:"licenseId"`
		} `json:"license"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(lite, &liteRes); err != nil {
		return "", ""
	}
	licenseID, grazieJWT = liteRes.License.LicenseID, liteRes.Token
	if grazieJWT == "" && licenseID != "" {
		payload, _ := json.Marshal(map[string]string{"licenseId": licenseID})
		if out, ok := post("/auth/jetbrains-jwt/provide-access/license/v2", string(payload)); ok {
			var accessRes struct {
				Token string `json:"token"`
			}
			if json.Unmarshal(out, &accessRes) == nil {
				grazieJWT = accessRes.Token
			}
		}
	}
	return licenseID, grazieJWT
}
