## Fixed

- The four form modals (ApiKeyPolicyModal, EditConnectionModal, CreateComboModal, AutoPingScheduleModal) wrap their one-time prop seeds in `untrack`, so the state is captured on purpose and the Svelte `state_referenced_locally` warning is gone (34 → 0) instead of hiding a stale prop read. `svelte-check` warnings drop from 73 to 39 with 0 errors; oxlint 0, build ok, 1023 bun tests pass.

## Verification

- `bun run check:svelte` — 0 errors, 0 "captures the initial value" warnings
- `bunx oxlint --deny-warnings` — 0
- `bun run build` — ok
- `bun test src scripts` — 1023 tests, 0 fail
