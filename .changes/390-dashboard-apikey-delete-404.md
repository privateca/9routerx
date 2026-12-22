## Fixed
- Return 404 when deleting an api key id that does not exist.

## Verification
- `go test ./internal/handlers/dashboard -run TestHandleDeleteApiKey_MissingReturns404 -count=1`
- Full local gates: `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev=HEAD ./...`.
