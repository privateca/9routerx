## Added

- Kimi inference requests now carry the X-Msh telemetry block
  (`Platform`, `Version`, `Device-Name`, `Device-Model`, `Device-Id`) that the
  reference web client sends, using the connection's stored device id and
  leaving any pre-existing header untouched.

## Verification

- `go test ./internal/proxy/executor -run Kimi -count=1`.
- The test asserts the registry header map is copied, not mutated, and that a
  connection-pinned header wins over the default.
