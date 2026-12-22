# One normalization for pool strategies

- **Fixed** `NextURL` comparing `p.Strategy == "random"` exactly while `IsProxyPoolRotation` accepted mixed case and surrounding spaces. A pool saved as `" Random "` counted as a rotating pool but every URL pick was round-robin.
- Both now use `normalizePoolStrategy` (lowercase + trim), so the strategy is read the same way at the pool level and the URL level.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestNextURL_NormalizesRandomStrategy` (round-robin strictly alternates, a random strategy repeats back-to-back with overwhelming probability); then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.
