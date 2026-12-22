## Fixed
- Dashboard requests no longer send the stored engine API key, so an open install stays usable after the first key is created (#366).

## Verification
- `bun test src/api/client.test.ts`
- `bun run check:svelte` and `bun run ratchet:svelte`
