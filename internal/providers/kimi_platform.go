// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import "strings"

// The Kimi Code endpoint rejects a Moonshot platform API key, so a key that is
// not a Kimi Code key must reach api.moonshot.ai instead.
const (
	KimiCodeAPIKeyPrefix  = "sk-kimi-"
	KimiPlatformBaseURL   = "https://api.moonshot.ai"
	KimiPlatformModelsURL = KimiPlatformBaseURL + "/v1/models"
)

// IsKimiPlatformAPIKeyShape reports whether an API key's shape is a Moonshot
// platform key rather than a Kimi Code key. Callers that can see the
// connection's authType must still gate on it: an OAuth access token never
// routes to the platform, no matter its shape.
func IsKimiPlatformAPIKeyShape(apiKey string) bool {
	return apiKey != "" && !strings.HasPrefix(apiKey, KimiCodeAPIKeyPrefix)
}
