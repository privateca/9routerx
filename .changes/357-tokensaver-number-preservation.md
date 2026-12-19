## Fixed
- System-prompt injection no longer rounds integers above 2^53 elsewhere in the request body, and fails open instead of panicking on a null body.

## Verification
- New regression tests in `prompts_number_preservation_test.go` fail on main and pass with the fix; full `internal/tokensaver` package passes.
