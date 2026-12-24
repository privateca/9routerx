## Fixed

- OAuth authcode client secrets come from the environment only (`GEMINI_CLI_OAUTH_CLIENT_SECRET`, `IFLOW_OAUTH_CLIENT_SECRET`); the built-in literals are removed so a missing env is visible instead of silently falling back (F1, hygiene).
- Per-key usage counters are flushed by a one-second background ticker (and the shutdown drain) instead of on the request path; the worst-case loss window is one interval (F2).
- `web/bun.lock` pins `devalue` 5.9.3 and `source-map-js` 1.2.2 (DY-01); `bun install --frozen-lockfile` passes.
- Pool member probes already close idle connections after each probe (`defer tr.CloseIdleConnections()`), which is the F6 recommendation.

## Verification

- `go test -count=1 ./internal/db/ ./internal/handlers/oauth/ ./internal/app/`
- `bun install --frozen-lockfile` (web) — 167 packages installed
