## Changed

- gofmt `internal/handlers/oauth/authcode.go` after the Google client-secret
  literal change. Formatting only; no value or behavior change.

## Verification

- `gofmt -l internal/handlers/oauth/authcode.go` prints nothing.
- `go build ./...`.
