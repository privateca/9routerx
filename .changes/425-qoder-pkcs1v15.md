## Changed
- Documented the `rsa.EncryptPKCS1v15` deprecation (SA1019) in `internal/proxy/executor/qoder.go` with a reasoned `//nolint:staticcheck` plus `//lint:ignore SA1019`, because the qoder upstream client protocol is locked to PKCS#1 v1.5. No crypto algorithm changed.

## Verification
- `go build ./...` and `go test -count=1 ./internal/proxy/executor/` pass.
- `golangci-lint run --new-from-rev origin/main ./internal/proxy/executor/...` reports 0 issues; standalone staticcheck no longer reports qoder.go.
