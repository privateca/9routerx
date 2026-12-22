## Fixed
- clientconfig tests: close response bodies flagged by bodyclose (3 call sites); whole-tree bodyclose sweep is otherwise clean.

## Verification
- `golangci-lint --enable=bodyclose ./internal/clientconfig/` → 0 issues; `go test ./internal/clientconfig/` passes.
