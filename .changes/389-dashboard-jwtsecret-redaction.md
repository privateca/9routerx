## Fixed
- Redact `jwtSecret` from dashboard settings responses and settings-history rows.

## Verification
- `go test ./internal/handlers/dashboard -run TestSettingsJWTSecretRedaction -count=1`
- Full local gates: `go build ./...`, `go vet ./...`, `go test ./... -count=1`.
