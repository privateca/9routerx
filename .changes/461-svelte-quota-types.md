## Fixed

- `QuotaTrackerView` and the quota helpers share one `ProviderConnectionLike` shape with `ProviderConnection` (the index signature that rejected the real connection type is gone), `ConnectionUsageResponse` gains the `message` field the usage endpoint returns, and the freebuff session status union includes `queued` (emitted while a slot is provisioned). `svelte-check` drops from 61 to 34 errors with zero left in `QuotaTrackerView.svelte`, `FreebuffSessionBanner.svelte` and `ProviderDetailView.svelte`; the ratchet baseline is tightened to 34.
- Smaller type fixes in the same files: unused `lastUpdated` assignments, `isActive` comparison, `autoPingEditing.name` nullability, unused `parseModelIds`/`getIconPath`/`freebuffConnection`, optional `proxyUrl`, `ModelOption.name` and the freebuff `expiresAt` type.

## Verification

- `bun run check:svelte` — 34 errors (was 61), 0 in the three touched files
- `bunx oxlint --deny-warnings` — 0
- `bun run build` — ok
- `bun run ratchet:svelte` — baseline tightened to 34
