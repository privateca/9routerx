# One relay pick per request

- **Fixed** edge-relay selection advancing the pool cursor twice per request: the provider config and the client both drew a URL from the same pool, so with an even URL count the client only ever saw half of them and the config could name a different relay than the one actually dialed. Both now share one memoized pick (`ConnectionData.ResolvedRelayURL`).
- **Fixed** the relay pick ignoring health-disabled URLs: it now goes through `NextUsableURL`, the same filter the dial path uses, so a URL the sweeper parked is never selected.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestRelayURLIsPickedOncePerRequest` / `TestRelayURLSkipsDisabledURL`, then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.
