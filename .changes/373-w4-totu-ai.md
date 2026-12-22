## Added
- TOTU AI (`totu-ai`) joins the API-key providers: one bearer key reaches every model id the NewAPI gateway sells, addressed provider-prefixed (`openai/gpt-5`, `anthropic/claude-opus-4.8`, `google/gemini-3.6-flash`). The keyed `/v1/models` feed is the live catalogue and any id the account holds is accepted (`passthroughModels`), so the three seed rows stay a hint.

## Verification
- `go test -count=1 ./internal/providers -run Totu`
- `go test -count=1 ./internal/proxy/executor -run ForwardTotuAI`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`
