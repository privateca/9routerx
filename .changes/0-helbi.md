## Added

- Helbi provider: OpenAI-compatible API-key lane with the live catalogue at
  `https://api.helbi.id/v1/models`.

## Verification

- `go test -p 1 ./...` (full suite, split in two runs; both pass)
- `go build ./...`
- `go run ./tools/sitegen/providercount -write` (provider total 401 -> 402)
