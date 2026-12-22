## Added
- Nodecode (`nodecode`) joins the API-key providers: a zero-data-retention OpenAI-compatible endpoint at `https://api.nodecode.ai/v1/chat/completions` serving Cyber v1 (`nodecode-cyber-v1`), with the public `/v1/models` metadata feed and passthrough model ids.

## Verification
- `go test -count=1 ./internal/providers -run Nodecode`
- `go test -count=1 ./internal/proxy/executor -run ForwardNodecode`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`
