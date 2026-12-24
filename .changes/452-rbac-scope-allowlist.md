## Fixed

- Dashboard access-token scope now enforces an explicit allowlist instead of a path denylist: TOTP enroll/verify/disable, tunnel/Tailscale control, vault rotation, settings history and rollback, CLI-tool config writes, OAuth import/auto-import, jailbreak import, proxy-pool deploy, dashboard fetch/proxy surfaces and log deletion require the admin scope (H-01, H-02, H-03, M-01, M-05, AZ-01..AZ-05, AZ-08).
- Scoped tokens can no longer read secret-bearing responses (`/api/settings`, `/api/tunnel/status`, `/api/settings/history`, provider header overrides, stored request details, console/audit/security logs, session memories, usage export), and PUT/PATCH `/api/settings` accepts only an allowlisted set of operator settings for non-admin tokens — including the password-change path (AZ-02, AZ-05, AZ-09).
- Side-effecting GETs (OAuth authorize/poll-status, notifications scan, provider model lists, TTS voices, usage per-connection, doctor, update check, headroom proxy) are refused to the read scope and CSRF-checked for cookie sessions (AZ-06).
- Settings history masks TOTP and tunnel/Cloudflare/Tailscale secrets and refuses rollback of those keys (H-03, AZ-03).
- Headroom proxy strips every `x-9r-*` gateway credential header before forwarding (AZ-07).
- The generic CLI-tool settings loop skips `hermes` so the per-profile handler is no longer shadowed (AZ-08).
- The SSRF guard blocks the Azure WireServer metadata address by IP range, and the proxy allowlist now matches host:port only (M-05).

## Verification

- `go test -count=1 ./internal/handlers/... ./internal/proxy/ ./internal/middleware/ ./internal/db/ ./internal/netguard/`
- `golangci-lint run --new-from-rev origin/main ./internal/middleware/... ./internal/handlers/... ./internal/db/... ./internal/netguard/... ./internal/proxy/...` — 0 issues
- New tests: `TestAccessTokenScopeMatrixSensitiveRoutes`, `TestSensitiveRoutesRequireAdminScope`, `TestRequireDashboardAuthChecksOriginOnSideEffectGETs`, `TestUpdateSettings_ScopedTokenAllowlistAndPasswordPath`, `TestSettingsHistoryMasksTOTPAndTunnelSecrets`, `TestHeadroomProxyStripsGatewayCredentialHeaders`, `TestCLIToolLoopSkipsExplicitHandlers`
