# perf(chat): no re-select for model locks in the combo fallback

The combo fallback loop read each candidate's model lock with
`IsConnectionModelLocked`, which re-selected `providerConnections` by id (once
or twice per connection attempt) and re-parsed the `data` blob every time. The
row is already loaded as `picked.Data`, so the lock is now read from it with
the same `ConnectionModelLocked` helper the query path uses.

The `backoffLevel` read in the account fallback deliberately stays a by-id
query after the attempt: a concurrent request may have raised the level while
this one was in flight, and the cooldown write must build on the latest value.
