## Fixed
- Backup export/import now carries all API key governance columns and combo budget columns, so a restore no longer silently lifts expiry, IP whitelist, request limits, or budget ceilings.

## Verification
- New round-trip test in `settings_backup_governance_test.go` fails on main with 20 assertions and passes with the fix, including legacy payload import.
