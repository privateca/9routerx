## Added
- Cursor IDE (`cursor`, alias `cu`) gets its wire executor: the AgentService `Run` ConnectRPC lane over HTTP/2 with the Cursor checksum headers, the hand-rolled protobuf request/response codec, the safe-storage session primitives (secret envelope, DPoP proof, Connect trailers), and the composer-thinking stream mapping. The provider leaves the hidden catalog again now that Check All can speak the real protocol.

## Verification
- `go test -count=1 ./internal/proxy/executor -run Cursor`
- `go test ./...`, `go vet ./...`, `go build ./...`
