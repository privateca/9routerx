## Fixed
- Settings history now records nested strategy/override mutations, and rollback works for values larger than 4KB.

## Verification
- New settings_history_snapshot_test.go fails on main and passes with the fix; internal/db package passes.
