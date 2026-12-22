# Dashboard probes use their own rotation cursor

- **Fixed** the dashboard pool test and connection probe consuming slots of the data plane's round-robin cursor. Every "test" click advanced the same `ProxyPool.index` production uses, so the order real requests saw was no longer a pure round-robin.
- Probes now call `NextProbeURL`, which walks the usable URLs with a separate `probeIndex`; production rotation is untouched. It still skips URLs the health sweeper disabled.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestNextProbeURL_DoesNotAdvanceRotation` (with a temporary delegate to `NextUsableURL` to prove the assertion fails), guard `TestNextProbeURL_SkipsDisabled`; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.
