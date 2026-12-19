## Added
- JetBrains AI (Grazie Lite) OAuth provider: fixed loopback PKCE, license provisioning from the id_token, Grazie JWT refresh, usage probe and request shaping.

## Verification
- `go test -count=1 ./internal/providers/ ./internal/proxy/oauth/ ./internal/handlers/oauth/ ./internal/proxy/executor/`
- New tests cover license provisioning/fallback, refresh re-provisioning, JS-style request coercion, callback-code cleaning and unissued-state rejection.
