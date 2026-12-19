## Fixed
- Truncated upstream web streams now surface as errors instead of a clean finish, and the CommandCode scanner buffer matches the other lanes at 10MB.

## Verification
- New stream_truncation_test.go covers every lane; all fail on main and pass with the fix.
