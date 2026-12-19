## Added

- GitHub Copilot requests now pick the lane from the model slug: GPT-6.x and
  GPT-5.5+ go to the Responses-native upstream, Claude models go to Copilot's
  native `/v1/messages`, and everything else keeps the OpenAI-compatible path.
- Context-overflow normalization applies on all three lanes.

## Verification

- `go test ./internal/proxy/executor -run 'Github|Copilot' -count=1`.
- New routing table test covers GPT-6.x, GPT-5.5+, the excluded bare GPT-5/5.4,
  and Claude detection with and without a provider prefix.
