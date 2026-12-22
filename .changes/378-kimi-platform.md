## Fixed
- A Moonshot platform API key on a `kimi` connection now reaches `api.moonshot.ai` (`/v1/chat/completions` or `/v1/responses` by lane) instead of the Kimi Code endpoint, which rejects platform keys. The split is gated on an `apikey` credential whose key is not a Kimi Code key (`sk-kimi-...`), so Kimi Code keys and OAuth access tokens keep their existing endpoints.

## Verification
- `go test -count=1 ./internal/providers ./internal/proxy/executor -run 'Kimi|Platform'`
- `go test ./...`, `go vet ./...`, `go build ./...`
