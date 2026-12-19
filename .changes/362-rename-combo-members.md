## Fixed
- Renaming a provider node now rewrites all combo members by provider prefix, including discovered models, without corrupting members that merely contain the old id mid-string.

## Verification
- New table-driven rename test fails on main in all three cases and passes with the fix; internal/db package passes.
