## Added

- Settings now exposes the operator settings that previously existed only in the settings blob: a **Routing Behavior & Admission** card (`providerMaxConcurrency`, `providerMaxQueue`, `quotaWaitEnabled`/`quotaWaitMaxSeconds`, `contextWindowFallbackEnabled`, `weightedCredentialScheduling`, `comboStickyRoundRobinLimit`, `seatAttemptBudgetMs`) and an **Integrations & Safety** card (`reversibleCompaction`, `statuslineEnabled`, `allowPrivateProviderURLs`, Uptime Kuma heartbeat + push URL + interval, `autoUpdate`, `updateCheckEnabled`, and the global `hiddenModels` list edited one pattern per line). The Edit Connection modal gains **Schedule Weight** (0 excludes a connection from rotation, blank = equal weight) and the provider overrides modal gains **Seat budget (ms)**.

## Fixed

- The Uptime Kuma heartbeat settings were never parsed into `SettingsData` (`applyUptimeKumaSettings` was missing), so a stored `uptimeKumaEnabled`/`uptimeKumaPushUrl` could never switch the heartbeat on; they are parsed now.
- Saving provider header overrides no longer wipes the provider's seat budget: `SetProviderOverride` patched the whole provider entry (headers-only saves dropped `seatBudgetMs`), and `GET`/`PUT /api/providers/{id}/overrides` now carry and accept `seatBudgetMs` (an omitted field keeps the stored value; negative values are refused).
- `PUT /api/connections/{id}` accepts `scheduleWeight` (non-negative integer; `null` clears it; negative/fractional/non-numeric refused) and `GET /api/connections` lists it back.
- Removed the phantom **Outbound Proxy** entry from the command palette and the unused `outboundProxy*` fields from the frontend `Settings` type — no backend setting or Settings section ever existed for them.
- The new numeric settings are validated as numbers at the settings boundary (`numericSettingKeys`).

## Verification

- `go test -run 'TestHandleUpdateSettings_UIGapSettingsRoundTrip|TestProviderOverridesSeatBudgetSurvivesHeaderSaves|TestHandleUpdateConnection_ScheduleWeight' ./internal/handlers/dashboard/`
- `go test ./internal/handlers/dashboard/ ./internal/db/`
- Web: `bun run build`; `bunx oxlint --deny-warnings`; `bun test src scripts` (1023 pass, incl. `hiddenModels.test.ts`); `bun run ratchet:svelte` (60 errors, baseline 63).
