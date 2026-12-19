## Fixed

- The NVIDIA NIM executor now drops the seven top-level params NIM answers
  with 400 (`client_metadata`, `prompt_cache_key`, `service_tier`,
  `anthropic_beta`, `thinking_budget`, `user_id`, `custom_field`), removes the
  minimax `thinking` object it answers with 422, and restores numeric tool
  schema constraints that arrived as strings. Clean bodies are forwarded byte
  for byte.

## Verification

- `go test ./internal/proxy/executor -run 'Nvidia|NIM' -count=1` plus
  `TestWireBodiesAreDeterministic`.
- A table test covers each rejected param, the minimax-only thinking drop, the
  glm thinking passthrough, schema coercion and the byte-identical clean path.
