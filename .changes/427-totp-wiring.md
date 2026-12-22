## Fixed
- Registered the four TOTP dashboard endpoints that already had complete handlers: `GET /api/totp/status`, `POST /api/totp/enroll/start`, `POST /api/totp/enroll/verify`, `POST /api/totp/disable` (production table and the tests-only mirror). They stay outside the admin-only set because each user manages their own factor.

## Verification
- `go vet ./...` exit 0; `go test -count=1 ./internal/handlers/ ./internal/handlers/dashboard/` both pass.
- Red-first `TestTOTPRouteWiringShape` and `TestSetupServerRouter_TOTPRoutesAreLive` guard the wiring.
