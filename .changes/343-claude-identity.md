## Changed

- The Claude provider identity now reports `claude-cli/2.1.337` and carries the
  full `Anthropic-Beta` set from the Go reference, adding the flags the old
  eleven-token list was missing (context-1m, web-search, tool-search-tool,
  cache-keepalive, files-api, environments and the thinking/fallback families).

## Verification

- `go test ./internal/providers -run ClaudeFingerprint -count=1`.
- The beta set is a superset of the previous list; no existing flag was dropped.
