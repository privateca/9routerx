## Changed

- Codex identity now resolves in layers: the `CODEX_CLIENT_VERSION`
  environment override wins, a background npm registry refresh caches the
  latest accepted version (last good wins), and the static `0.177.4` pin is the
  floor. The npm layer can be switched off with
  `CODEX_CLIENT_VERSION_AUTO=false`.

## Verification

- `go test ./internal/providers -run 'Codex|ClientIdentity' -count=1` covers env
  precedence, pin fallback, a mock registry refresh, last-good-wins and version
  comparison.
- `go test ./internal/handlers/media -run CodexSTT`, plus the chat and dashboard
  packages, stay green with the layered identity.
