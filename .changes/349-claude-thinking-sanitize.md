## Changed

- `executor.SanitizeClaudeThinking` / `SanitizeClaudeThinkingBody` normalize the
  `thinking` object before a Claude Messages call: `display` is removed when
  thinking is disabled, adaptive thinking is clamped to `summarized`/`omitted`,
  and non-adaptive thinking no longer forwards the experimental
  `updates`/`highlights` values.
- The chat fallback path applies the sanitizer only for Claude-shaped upstream
  bodies, before the thinking-summary beta flag is decided.
- Unchanged bodies stay byte-identical; changed bodies are re-marshalled with
  deterministic key ordering so the cached prompt prefix stays stable.

Signed thinking capture (`captureClaudeThinking` and its stream accumulator)
needs translator helpers that this tree does not have yet; it is deferred, not
silently dropped, and is listed in the parity disposition.

## Verification

- `go test ./internal/proxy/executor -run 'ClaudeThinking|SanitizeClaude' -count=1`.
- `go build ./...`.
