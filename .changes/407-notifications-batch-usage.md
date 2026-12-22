# perf(notifications): one batched quota read instead of one query set per key

`scanKeys` called `GetApiKeyTokenUsageByID` inside its loop over every active
key, and that reader costs three queries plus a ledger index scan per row. It
now collects the keys that carry a token quota and reads them once with
`GetApiKeyTokenUsageForKeys` (two statements for the whole set). A failed batch
leaves the map empty, which under-reports exactly like the per-key read did
when it errored, so a database problem cannot raise a false quota alert.
