## Fixed

- The dashboard login routes (`/api/auth/login`, `/api/auth/login/totp`, including the `/v1/api/...` alias) now reject a `Host` header that is not an IP literal, `localhost` / `*.localhost`, the configured listen hostname, or a configured tunnel / Tailscale hostname — closing the DNS-rebinding path that reached the fresh-install default-password guard from loopback (H-04, AZ-10).
- The backup export gate no longer trusts `requireLogin=false`: the database download always needs a dashboard session, the local CLI token or a verified password step-up, so a dummy `x-9r-password` header on a login-off install answers 401 instead of handing out the database (M-02).
- Session cookie `Secure` is now set on direct TLS (`r.TLS != nil`) and on `X-Forwarded-Proto: https` only when the socket peer is a loopback or trusted proxy; `ClearCookie` carries the same `Secure` attribute as `SetCookie` (L-02).

## Verification

- `go test -count=1 ./internal/auth/ ./internal/middleware/ ./internal/handlers/...`
- `golangci-lint run --new-from-rev origin/main ./internal/auth/... ./internal/handlers/... ./internal/middleware/...` — 0 issues
- New tests: `TestLoginRejectsUntrustedHost`, `TestLoginAllowsConfiguredTunnelHost`, `TestExportDatabase_RequireLoginFalseStillNeedsCredential`, `TestSecureCookieRules`, `TestClearCookieMirrorsSecure`
