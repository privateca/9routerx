### Changed
- FreeMilk login form now explains how to capture the redirect URL (browser history or DevTools Network with Preserve log), the 10-minute single-use session limit, and shows a static hint under backend errors.

### Verification
- `cd web && bun run build`
- `cd web && bun run ratchet:svelte`
- Local dashboard with `FREEMILK_ENABLED=true`: before/after screenshots in `docs/screenshots/`.
