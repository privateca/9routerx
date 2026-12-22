# Provider rotation skips pools with no usable URL

- **Fixed** `ActivePoolIDs` treating a pool as a rotation candidate whenever it carried any URL string, even when the health sweeper had disabled every one of them. Such a pool cannot serve a request, so it took a share of the traffic and the single-pool resolver then failed the whole request instead of using the next pool.
- The filter now mirrors `GetProxyPool` precedence (`urls` first, legacy `proxyUrl` fallback) and ignores URLs marked `disabled` in `data.health`.
- Partial pools stay in rotation; `NextUsableURL` still avoids their disabled URLs.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestResolveProviderProxyPoolID_SkipsPoolWithOnlyDisabledURLs`; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.
