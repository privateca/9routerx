## Added
- Atlara (`atlara`) joins the API-key providers: one bearer key reaches open models (DeepSeek, GLM, Qwen) plus Claude, GPT and Gemini over the OpenAI-compatible endpoint `https://api.atlara.ai/v1/chat/completions`, with keyed live catalogue discovery at `/v1/models` and passthrough model ids.

## Verification
- `go test -count=1 ./internal/providers -run Atlara`
- `go test -count=1 ./internal/proxy/executor -run ForwardAtlara`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`
