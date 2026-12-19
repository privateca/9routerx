## Fixed
- The Freebuff region-flagged banner now explains how to recover: route the connection's egress through an allowed region first, retry the session, and switch accounts only if requests are still refused.

## Verification
- `npm run ratchet:svelte` (60 errors, baseline 63) and `npm run lint` in `web/`.
- Mocked dashboard render of the `country_blocked` state with the new hint visible.
