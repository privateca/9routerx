## Added
- Desearch (`desearch`) joins the web-search providers: `https://api.desearch.ai/web` takes a raw bearer key and answers GET requests, so the search lane maps `query`/`prompt` and `offset` (0-100, sent as `start`) onto the query string and forwards no body.

## Verification
- `go test -count=1 ./internal/handlers/media -run Desearch`
- `go test -count=1 ./internal/providers -run Desearch`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`
