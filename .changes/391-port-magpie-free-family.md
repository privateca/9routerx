## Added
- Three opt-in combo routing strategies ported from magpie: `freefirst` (spend free models before paid), `freeexpiring` (free quota lost soonest first) and `freecheapest` (free, then the cheapest paid, ties by soonest window). The dashboard lists all three.

## Verification
- `go test ./internal/routing -run TestOrderFree -count=1`
- `go test ./internal/handlers/chat -count=1`
- `go vet ./...`, `go test ./... -count=1`
