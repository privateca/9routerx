## Added

- Settings → **Response Watermark** card: the watermark footer settings (`watermarkText`, `watermarkEnabled`) now have a UI — a toggle plus the footer text field, hydrated from `GET /api/settings` and saved with the rest of the settings; the save path invalidates the middleware cache so a new text lands on the next request.

- The shipped watermark footer default is now the three-line community footer (`Support & Join our community :` / `9RouterX - https://yanstd888.github.io/9routerx/` / `Telegram - https://t.me/aiclub_id`) in the middleware constant, `DefaultSettings`, the `GetWatermarkConfig` fallback and the Settings card default/placeholder; the footer field is a textarea so the multi-line text edits as typed. Installs that already stored their own `watermarkText` keep it until edited in Settings.

## Fixed

- The response watermark footer now covers the **Claude Messages** (`/v1/messages`) and **OpenAI Responses** (`/v1/responses`) lanes in addition to Chat Completions, streaming and non-streaming. Claude non-stream appends the footer to the last text content block and Claude streaming injects one extra text content block (start/delta/stop at the next free index) right before `message_delta`/`message_stop`; Responses non-stream appends to the last `output_text` part and Responses streaming injects one `response.output_text.delta` right before `response.output_text.done` and patches every full-text carrier after it (`output_text.done`, `content_part.done`, `output_item.done`, `response.completed`/`response.incomplete`) to the same text, shifting `sequence_number` on native streams so the numbering stays strictly increasing. Tool-call-only and reasoning-only turns stay untouched on every lane.

## Verification

- `go test ./internal/middleware/ -run TestWatermark` — Claude non-stream last text block / tool-only untouched; Claude stream footer block before `message_delta` / tool-only untouched / frames split across writes; Responses non-stream `output_text` / no-text untouched; Responses stream injected delta + done/content_part.done/output_item.done/completed patched / `sequence_number` shift / no-text untouched; sibling routes (`messages/count_tokens`, `responses/compact`, `embeddings`, `models`) untouched.
- `TestHandleUpdateSettings_WatermarkRoundTrip` — the Settings card's save payload lands in `GetWatermarkConfig()` and `GET /api/settings` returns both fields; toggling off keeps the text.
- `go test ./internal/middleware/ ./internal/handlers/...`; `go vet ./internal/middleware/...`; `go build ./...`; `golangci-lint run --new-from-rev origin/main` 0 issues.
- Web: `bun run build`, `bunx oxlint --deny-warnings`, `bun test src scripts` (1017 pass), `bun run ratchet:svelte` (60 errors, baseline 63).
