## Added
- Tune advisor: `GET /api/tune` replays this router's usage history and advises a compaction window per model, with the cost curve behind the pick. Read-only — it never writes config or settings.

## Verification
- `go test ./internal/tune ./internal/db ./internal/handlers/dashboard -count=1`
- `go vet ./...`, `go test ./... -count=1`
