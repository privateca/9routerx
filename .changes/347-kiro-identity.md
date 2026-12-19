## Changed

- New `internal/proxy/kiroidentity` package builds the Kiro IDE identity from a
  stable per-account seed (`clientId > refreshToken > profileArn > apiKey >
  accessToken`) instead of a static `kiro-cli/1.0.0` string.
- Kiro OAuth refresh (AWS SSO OIDC and social) sends the same User-Agent /
  `x-amz-user-agent` pair.
- Kiro inference sends the streaming identity instead of
  `AWS-SDK-JS/3.0.0 kiro-ide/1.0.0`, whose version is below Kiro's client gate.

## Verification

- `go test ./internal/proxy/kiroidentity ./internal/proxy/oauth ./internal/proxy -run Kiro -count=1`.
- `go build ./...`.
