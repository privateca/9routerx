## Fixed

- The five schema probes (`apiKeys` budget/per-key columns, `usageHistory` team/combo columns, `combos` budget) cache only a successful answer: a transient query error is no longer cached as "column absent" for the life of the process (CCE-05).
- Periodic budgets reserve in-flight requests atomically: the decision folds outstanding holds into the measured spend and holds one unit per armed axis until the request ends, so parallel requests can no longer all pass on the same ledger read (F-16).
- The SSE idle watch waits for its timer goroutine before cancelling and marks expiry only on a real idle deadline; a parent cancellation is reported as an error instead of a clean EOF (CCE-02).
- Worker goroutines (combo fusion, arena, jailbreak import, proxy-pool test, harvest probe, usage providers, usage writer jobs) recover panics and log them instead of crashing the gateway (CCE-06).
- The daily usage aggregate skips the update on a read failure other than "no row" and treats corrupt JSON as an error, so a transient failure no longer overwrites a day with one request (CCE-04).
- OAuth token refresh flights are bounded by a 60 s timeout and refresh clients by a 30 s timeout, so a stalled token endpoint cannot hold the refresh lock forever (CCE-03).
- `usageHistory` rows go through the non-droppable usage-writer path; failed attempts that consumed upstream tokens are recorded with status `error`, cost 0 and no client attribution (F-17, F-18).
- Settings integers and retry/concurrency limits are clamped to the int32 range before atomic stores/comparisons (L-09).

## Verification

- `go test -count=1 ./internal/db/ ./internal/budget/ ./internal/handlerutil/ ./internal/proxy/... ./internal/handlers/chat/ ./internal/handlers/dashboard/ ./internal/middleware/`
- `golangci-lint run --new-from-rev origin/main` — 0 issues
- New tests: `TestSchemaProbeRetriesAfterError`, `TestSchemaProbeCachesFalseAfterSuccess`, `TestReserveConcurrentAdmitsExactlyBudget`, `TestReserveRefusesAtCeilingAndReportsMeasuredSpend`, `TestIdleWatchScanSuccessDoesNotMarkExpired`, `TestIdleWatchParentCancelReportsError`, `TestIdleWatchIdleTimeoutEndsCleanly`, `TestRecoverWorkerRecoversPanic`, `TestDedupRefreshTimesOut`, `TestRefreshHTTPClientBoundsTimeout`; updated `TestParseDailyDataPure` and `TestLogFailure_DifferentiatesCanceledFromError`
