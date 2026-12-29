## Fixed
- Embedded dashboard login through omniroute's 9router frame: the proxy strips `Cookie`/`Set-Cookie` and injects the stored engine key on every request. An embed-marked login now echoes the dashboard session in `x-9r-session` and the SPA stores and replays it on embed requests, so protected APIs work after login. Proxied `/dashboard/*` page navigations serve the SPA shell instead of a 302 to `/login`, keeping reloads inside the frame; an absent session on embed requests answers 401 so the SPA returns to its in-frame login view.

## Verification
- `go test ./internal/auth/ ./internal/middleware/ ./internal/handlers/dashboard/`
- `bun test src/lib/basePath.test.ts src/components/connections/types.test.ts` and `bun run build`
- Temp engine curl flow: login with `x-9r-embed: 1` returns `x-9r-session`, `/api/settings` with the header returns `backgroundAnimation: "static"`, root cookie flow unchanged.
