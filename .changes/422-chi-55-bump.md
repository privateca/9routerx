## Changed
- Bump `github.com/go-chi/chi/v5` from v5.4.0 to v5.5.0, closing the package-level govulncheck finding GO-2026-6824. No other dependency changed.

## Verification
- `go build ./...`, `go test -count=1 ./internal/db/ ./internal/handlers/chat/`, and `govulncheck ./...` (no vulnerabilities found).
