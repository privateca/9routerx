## Fixed

- The container image runs as a non-root user (`9routerx`, uid 10001) that owns `/data`; the three base images are pinned by digest, the binary is built with `-trimpath -buildvcs=false`, `THIRD_PARTY_LICENSES` ships inside the image, and the compose file publishes `127.0.0.1:20128:20128` with an explicit `HOST=0.0.0.0` (M-07/F18).
- Pi `models.json` is created in a 0700 directory, written 0600, and an existing loose file is tightened to 0600 (GS-04).
- Hermes `config.yaml` is written 0600 (tightening existing files), the default profile directory is 0700, and `.env` is tightened to 0600 (GS-05).
- Gemini debug dumps use `os.CreateTemp` with a random name and 0600 instead of fixed `/tmp` paths that could follow a planted symlink (GS-06).

## Verification

- `go test -count=1 ./internal/handlers/media/ ./internal/proxy/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/media/... ./internal/proxy/...` — 0 issues
- New tests: `TestWritePiConfigTightensPermissions`, `TestWriteHermesConfigPermissions`, `TestWriteDebugDumpCreatesUniqueFiles`
