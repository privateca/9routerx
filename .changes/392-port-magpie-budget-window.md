## Added
- Budget windows can now follow a provider's reported quota reset: when a connection carries a `quotas` snapshot with `resetAt`, the per-period budget window ends exactly at that instant instead of calendar midnight. Without a reported window the calendar window is unchanged. Reroute-on-breach behavior is untouched.

## Verification
- `go test ./internal/budget -count=1`
- `go test ./internal/middleware -count=1`
- `go vet ./...`, `go test ./... -count=1`
