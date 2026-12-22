# Proxy pools are read fresh, rotation is scoped per database

- **Fixed** `GetProxyPool` returning a cached pool object over the freshly read row: a pool edited by another writer sharing the database (dashboard, sweeper) stayed stale until restart, and two databases holding the same pool id returned each other's pool. The value is now always the row just read.
- **Fixed** the round-robin cursor being carried by that cached object: it lives in `proxyPoolRotations`, keyed by database handle and pool id, so rotation survives fresh reads, stays isolated between databases, and a concurrent `LoadOrStore` can no longer resurrect a deleted pool.
- **Kept** existing behavior: a pool not obtained through `GetProxyPool` still rotates on its own counter.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestGetProxyPool_ReadsFreshRow`, `TestGetProxyPool_IsScopedToItsDatabase`; guard `TestGetProxyPool_KeepsRotationAcrossReads`; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.
