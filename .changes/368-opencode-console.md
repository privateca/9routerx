### Added

- **OpenCode Console OAuth** for `opencode-go` and `opencode-zen`: both providers now
  support the Console device grant alongside API keys, store the account and
  organization identity on the connection, and refresh through the JSON token grant.

### Verification

- `go test ./...`
- `go build ./...`, `go vet ./...`
