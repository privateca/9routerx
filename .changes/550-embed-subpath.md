## Fixed
- SPA path-prefix support for the omniroute embed: served under a sub-path (`<base href>` injected by the proxy), the dashboard's path-absolute `fetch('/api/...')` calls are rewritten onto that prefix and service-worker registration is skipped, so the embedded dashboard talks to its own engine instead of the parent origin's API. A failed settings fetch now falls back to the static background instead of animated.

## Verification
- `bun test src/lib/basePath.test.ts` (root vs embed prefix, double-prefix, absolute/protocol-relative passthrough) plus the embedded dashboard checked through omniroute's proxy.
