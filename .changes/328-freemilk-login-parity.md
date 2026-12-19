## Fixed
- FreeMilk login sends `user_info` (email, name) alongside the Google identity token, and a rejected request now names the host that rejected it plus the safe Google OAuth error code.

## Verification
- `go test ./internal/providers/freemilk/... ./internal/handlers/oauth/... ./internal/handlers/media/...`
- `go build ./...`
