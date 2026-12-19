## Fixed

- The deepseek-web stealth identity now reports client version `2.10.2`,
  matching the current web bundle, instead of the stale `2.5.0` value that the
  site answers with a client-must-update toast.

## Verification

- `go test ./internal/proxy/executor -run DeepSeek -count=1`.
- The pinned client-block fixture and its assertion both carry `2.10.2`; the
  User-Agent is unchanged because it never embeds the client version.
