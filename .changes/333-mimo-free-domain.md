## Fixed

- The mimo-free lane now targets `api.xiaomimimo.com` instead of the
  unresolvable `api.xiaomimimimo.com` host, and a guard test pins the
  handler endpoints to the correct host.

## Verification

- `grep -rn xiaomimimimo --include='*.go' .` returns no matches.
- Guard test compares the parsed host of both handler URLs with
  `api.xiaomimimo.com`; before the patch the host carried the repeated
  prefix and the assertion failed.
