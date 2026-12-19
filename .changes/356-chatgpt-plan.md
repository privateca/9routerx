## Added

- ChatGPT plan (SIWC) provider lane: OAuth PKCE sign-in with the `resource`
  parameter, nonce and id_token claim checks, and a refresh bound to the
  `oaiapp_` client and `earliest_refresh_at` gate.
- Responses API executor for the plan lane with the plan endpoint's field
  omissions, tool whitelist, and `store: false` / `stream: true` contract.

## Verification

- `go test ./internal/handlers/oauth ./internal/providers ./internal/proxy/oauth ./internal/proxy/executor`
- `go build ./...`
- `go run ./tools/sitegen/providercount -write` (provider total 400 -> 401)
- `npm run check:svelte` matches `origin/main` (60 errors / 70 warnings,
  all pre-existing; only line numbers shift in ProviderDetailView.svelte)
- `bun test src scripts` (1017 pass) and `bun run build`
