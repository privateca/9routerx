## Added
- Command Code Go (`commandcode-go`, alias `cmc-go`) joins the OAuth providers: the studio key (`user_...`) signs in at `commandcode.ai/studio`, and the CLI `/v1/generate` lane sends the 1.96.2 CLI identity headers with a per-conversation `x-session-id` plus project slug/taste-learning hints. The OAuth handler mints or echoes `state`, redirects through the dashboard `/callback`, and validates the pasted callback (apiKey/state required, explicit errors surfaced); the dashboard auto-import reads a local Command Code config when present.

## Verification
- `go test -count=1 ./internal/providers ./internal/proxy/executor ./internal/handlers/oauth ./internal/handlers -run 'CommandCode|Commandcode'`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`
