## Fixed
- Ollama's native NDJSON streams (`ollama`, `ollama-local`) now relay to the client as sent, keeping the upstream media type, instead of being read as one JSON document and failing with a 502 "unparseable body with status 200". The exemption stays scoped to the Ollama family, so NDJSON from any other provider still fails over.

## Verification
- `go test -count=1 ./internal/proxy/executor -run OllamaNDJSON`
- `go test ./internal/proxy/...`, `go vet ./internal/proxy/...`, `go build ./...`
