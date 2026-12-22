## Fixed
- Translator body rewriters preserve integers above 2^53, and RTK truncation stays on UTF-8 rune boundaries.

## Verification
- New number-preservation and RTK UTF-8 tests fail on main and pass with the fix; translator and tokensaver packages pass.
