## Changed

- Rename the Baidu Yiyan/ERNIE web provider from `muse-web` to `yiyan-web`.
  `muse-web` and `mweb` remain request aliases, and stored `muse-web`
  connections migrate to the canonical id on boot.

## Verification

- `go test ./internal/providers ./internal/proxy/executor ./internal/webexec ./internal/browserlogin ./internal/db ./internal/sessionvault ./internal/handlers/dashboard`
- `go test ./...`
- `go build ./...`
- `npm run check:svelte` reports no diagnostics in the touched web files.
