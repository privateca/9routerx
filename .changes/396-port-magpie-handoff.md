## Added
- `internal/handoff`: the listening socket is handed from one gateway process to its replacement over a unix socket (pointer, SCM_RIGHTS, ack), so a restart never closes the port. LISTEN_FDS fd 3 is taken too. Opt-in via `9ROUTERX_HANDOFF=1`; Windows is a stub that falls back to the old restart path, and without the env the start-shutdown order is unchanged.

## Verification
- `go test ./internal/handoff -count=1` (Windows stub locally; the unix path runs in the Linux CI, including a two-process restart that never refuses a connection)
- `go vet ./...`, `go build ./...`, `go test ./... -count=1`
