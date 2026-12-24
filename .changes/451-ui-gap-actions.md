## Added

- **Combos** header now carries the additive generators that previously existed only as endpoints: **Auto Free** (`POST /api/combos/auto-free`, rebuilds the free-tier combo from connected free models), **Auto Family** (`POST /api/combos/auto-family`, one fallback combo per usable model family) and **Import Presets** (new dialog over `GET/POST /api/combos/presets` for the Claude and Cursor preset sets, with an exists/new preview and "create missing").
- **Plans** table gains an **Apply plan to API keys** action (new dialog over `POST /api/plans/{id}/apply-keys`): pick keys from the live key list, select all, apply in one transaction and see the applied count.
- **Providers** overview gains a **Sync catalog** button (`POST /api/models/catalog-sync` from `GET /api/models/catalog-sync`) that refreshes the models.dev model catalog and reports the resulting model count.
- **Pi CLI settings** card in CLI Tools (the Pi tool detail now renders it, like the Hermes card): reads `GET /api/cli-tools/pi-settings` (installed, config path, saved block), saves base URL / API key / default model through `POST` (writes the `9router` provider block into `models.json`) and removes the block through `DELETE`.

## Verification

- Web: `bun run build` ok; `bunx oxlint --deny-warnings` ok; `bun test src scripts` 1023 pass / 0 fail; `bun run ratchet:svelte` 61 errors (baseline 63).
