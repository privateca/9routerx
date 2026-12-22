# Random pool strategy stays random with disabled URLs

- **Fixed** `NextUsableURL` falling back to strict round-robin whenever any URL was health-disabled, even for a pool whose strategy is `random`. The pool-level strategy promised randomness that the filtered URL path silently dropped.
- The filtered path now mirrors `NextURL`'s random branch over the usable URLs (and keeps the round-robin fallback if the system random source errors).
- No dependency added; `go.mod` untouched.

Verification: red-first `TestNextUsableURL_KeepsRandomStrategy` (round-robin over two usable URLs never repeats back-to-back; a random pick does so almost surely); `TestNextUsableURL_SkipsDisabled` still green; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.
