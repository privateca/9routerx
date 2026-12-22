## Added
- Three push destinations in the webhook fan-out: Pushover, DingTalk and ServerChan, selectable from the dashboard's webhook target form like the existing channels.

## Changed
- `postJSON` now delegates to a shared `postRaw`, so a form-encoded adapter gets the same SSRF guard, timeout and non-2xx reporting as the JSON ones.

## Verification
- `go test ./internal/webhooks -count=1`
- `npm run build` (web), `go build ./...`, `go vet ./...`, `go test ./... -count=1`
