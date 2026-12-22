## Added
- `internal/freeresilience`: the recovery scheduler now waits for the remaining time to the next aligned instant instead of a fixed tick, on one injected clock, so a late pass does not push the next one out and loops sharing an interval wake together.

## Verification
- `go test ./internal/freeresilience -run Scheduler -count=1`
- `go vet ./...`, `go build ./...`, `go test ./... -count=1`
