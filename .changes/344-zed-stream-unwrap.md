## Fixed

- The Zed JSONL adapter now unwraps Zed's own envelopes: `{"event":...}`
  lines forward only the provider chunk, a `failed` status becomes an OpenAI
  error chunk, and `stream_ended` terminates the stream with `[DONE]` instead
  of being forwarded as an unknown event.

## Verification

- `go test ./internal/proxy/executor -run Zed -count=1`.
- The new envelope test failed on the old adapter (all three lines were
  forwarded verbatim) and passes after the change.
