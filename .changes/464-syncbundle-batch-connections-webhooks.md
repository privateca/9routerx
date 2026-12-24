# perf(syncbundle): batch-load connections and webhooks once instead of per-item lookups

`importConnections` called `repo.GetProviderConnectionById(c.ID)` per connection
and `importWebhooks` called `repo.GetWebhookTarget(ctx, t.ID)` per webhook target,
so importing a bundle with N connections/webhooks issued N SELECT queries.

Both now batch-load once:
- `importConnections` calls `repo.ListProviderConnections(ctx, nil, false)` once
  and builds an in-memory map keyed by connection ID for O(1) lookups.
- `importWebhooks` calls `repo.ListWebhookTargets(ctx)` once and builds an
  in-memory map keyed by webhook target ID for O(1) lookups.

Per-item create/update calls remain unchanged — only the existence check is
batched, mirroring the pattern applied to `importCombos` in #442.

## Verification
- `go build ./internal/syncbundle/`
- `go test ./internal/syncbundle/ -count=1` — all pass
