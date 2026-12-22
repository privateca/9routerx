# Agent memory over the stored web sessions

- **Added** `internal/agentmemory`: deterministic topic extraction and cosine similarity in pure Go (no model, no ONNX, no cgo), plus a JSON memory store with per-record cursors and per-provider dedupe. Credential-looking runs are never kept.
- **Added** `sessionvault.List` over every provider, sharing the row scan with `ListByProvider`; reads still go through the existing unseal path.
- **Added** dashboard endpoints `GET /api/sessions` (metadata only), `GET /api/sessions/memories`, `POST /api/sessions/distill`.
- **Added** the read-only Sessions dashboard page listing stored sessions and distilled memories, with one explicit Distill button. Default stays OFF: no file, no run, no change to existing behavior.
- **Fixed** nothing else; no dependency added, `go.mod` untouched.

Verification: `go test ./...`, `go vet ./...`, `go build ./...`; `tsc -b`, `vite build`, `oxlint`; `golangci-lint` on the touched packages.
