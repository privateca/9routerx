### Fixed
- The OpenCode Zen quota reader now calls `GET https://opencode.ai/zen/go/v1/usage` instead of `/zen/v1/usage`, which answers 404 and left every Zen connection with "usage API error (404)" while chat traffic worked.
- `zenUsageURLFromBase` rewrites a `/zen/v1` connection base to `/zen/go/v1` only for the opencode.ai origin; a relay that proxies `/zen/v1/chat/completions` keeps its own `/zen/v1/usage` route.

### Verification
- `TestZenUsageURLFromBase` covers the official lane, an `api.opencode.ai` subdomain, a plain relay, a relay on `/zen/v1`, the no-suffix case and an empty base.
- `TestOpenCodeZenQuotaParsesProviderShape` (integration build tag) keeps its `127.0.0.1` stand-in on `/zen/v1/usage`, which asserts the custom-endpoint branch.
- `go build ./...`, `go test ./internal/handlers/dashboard/`, `go test -tags integration ./internal/integration/ -run TestOpenCodeZen` and `gofmt` all clean.
