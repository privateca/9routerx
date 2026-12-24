## Fixed

- `CancelBatch` reports a sentinel error (`db.ErrBatchNotCancellable`) matched with `errors.Is` instead of comparing an error string (F5).
- Removed the unused `expandComboModels` wrapper (F3).
- `build.sh` no longer uses a one-item quoted `for` list (ShellCheck SC2066) (DY-04).
- `ARCHITECTURE.md` no longer states a stale release version — it points at `VERSION` (F-29).
- `.env.example` documents `ROUTER_MASTER_KEY`, `DB_PATH`, `TRUST_PROXY`, `TRUST_CLOUDFLARE` and `TRUSTED_PROXIES` (F-30).

## Verification

- `go test -count=1 ./internal/handlers/batches/ ./internal/db/ ./internal/handlers/chat/`
- `bash -n build.sh`
