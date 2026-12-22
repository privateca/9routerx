## Added
- `internal/library`: MCP server definitions are stored once (a JSON file under the data dir) and injected into clients by the adapters' own `Apply` via `Options.MCPServers` — no second writer. `crush` and `opencode` carry the entries (`mcp.<name>`); `Reset` removes them. No definitions file means no definitions, and `Inject` then touches nothing. Claude Code's user-scope file and codex's TOML arrays are out of reach of the existing write paths, so they are not written.

## Verification
- `go test ./internal/clientconfig ./internal/library -count=1`
- `golangci-lint run ./internal/library/... ./internal/clientconfig/...` → 0 issues
- `go vet ./...`, `go build ./...`, `go test ./... -count=1`
