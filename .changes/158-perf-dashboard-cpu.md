## Fixed
- Dashboard idle CPU burn: the notification bell ran an always-on
  `animate-pulse` and the background animation ran a synchronous
  `getAnimations()` filter on every frame. The bell badge now reads the
  existing store (no polling dot); the animation filter is batched
  through `requestAnimationFrame`.
- Goroutine leak on the jailbreak model catalog: every
  `/api/jailbreak/models/catalog` request constructed a fresh
  `ChatHandler`, whose constructor spawns janitor and sweeper
  goroutines that live for the process lifetime — 153 janitors +
  153 sweepers after 200 hits. Both mount sites now reuse the
  boot-built engine `ChatHandler`; nil-field test builds get a local
  throwaway that is never cached back (data race).
- `backgroundAnimation` now defaults to `static` server-side on every
  `GET /api/settings` (absent or stale rows normalized) and is mirrored
  in the SPA initial state. `auto` remains an explicit operator choice.
## Verification
- `go build ./...` and `npm run build` green.
- 200-hit catalog regression flat at 35 goroutines (was 335).
- Headless dashboard renderer 97-98% → 0% CPU.
- `GET /api/settings` ships `backgroundAnimation=static`.
