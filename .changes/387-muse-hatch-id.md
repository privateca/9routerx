## Changed

- The muse.ai Hatch lane is published as `muse-hatch`. `musat-web` and `musat` remain valid entry points, and the legacy `muse-web` id still resolves to `yiyan-web`.

## Verification

- `go test ./internal/providers -count=1`
- `go build ./...`, `go vet ./internal/providers/...`
