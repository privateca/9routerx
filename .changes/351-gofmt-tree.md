## Changed
- gofmt applied to the Go files that carry no pre-existing errcheck/staticcheck finding (57 files on the current main), so the `--new-from-rev` lint ratchet stays green while the tree gets cleaner.

## Verification
- `gofmt -l` over every changed file is empty; `go build ./...` passes.
- Files with pre-existing findings are excluded until those findings are paid down; reformatting them would resurface every finding as "new" in the ratchet.
