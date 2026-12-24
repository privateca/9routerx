## Fixed

- `svelte-check` is at **0 errors** (was 34 after PR-1, 63 at the ratchet baseline): the App shell narrows settings before reading `displayCurrency`/`backgroundAnimation`, completes `pageMeta` for `media-video` and `keys`, drops the unused store import and dead helper; the icon badges take their tooltip from a wrapper span (IconProps has no `title`); the duplicate `ResolvedPickerExtras` import, the `isAutoFreeBusy`/`isAutoFamilyBusy` prop names, unused icon imports/props/state (CliToolsView, QuotaTable, TtsExampleCard, ProviderTopologyCard, App), the number/boolean `isActive` comparisons, the `stt`/`tts` capability comparisons in MediaProviderDetail (and its `key`→`apiKey` payload field), the `RecentRequestItem.tokens` read in AnalyticsView, the missing `SubmitEvent` argument wiring on AddCompatibleNodeModal, and the Tools catalog env-var typing are all fixed.
- `bun run ratchet:svelte` baseline tightened to 0.

## Verification

- `bun run check:svelte` — 0 errors (4644 files)
- `bunx oxlint --deny-warnings` — 0
- `bun run build` — ok
- `bun test src scripts` — 1023 tests, 0 fail
