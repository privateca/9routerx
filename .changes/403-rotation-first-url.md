# Pool rotation starts at the first URL

- **Fixed** the round-robin counter being used after increment, so the first pick after start (or restart) was `URLs[1]` and index 0 was only reached after a full cycle. Both `NextURL` and the usable-URL path are now zero-based.
- `TestNextURL_RoundRobin` asserted the old off-by-one sequence; its expectation now encodes the correct `a, b, c, a` order instead of being relaxed.
- No dependency added; `go.mod` untouched.

Verification: `TestNextURL_RoundRobin` red with the corrected expectation, green after the fix; `TestNextUsableURL_SkipsDisabled` still green; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.
