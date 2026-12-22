## Added

- ACP stdio lanes for the local `devin`, `agy`, and `opencode` CLIs (`devin-cli`, `agy-acp`, `opencode-acp`), with per-CLI model selection, streamed text, and gateway-answered permission requests.

## Verification

- `go test ./...`, `go build ./...`, `go vet` on the touched packages.
- Mock stdio test covers all three model-selection modes, permission reject/allow, update parsing, and the non-stream HTTP path.
