## Fixed

- The Google OAuth client secret no longer carries a duplicated
  `GOCSPX-` prefix, so authorization and refresh requests send the
  single-prefix value expected by Google.

## Verification

- `grep -c GOCSPX- internal/handlers/oauth/authcode.go` reports one
  occurrence after the change.
- The secret value is not reproduced in this fragment, the commit, or
  the pull request.
