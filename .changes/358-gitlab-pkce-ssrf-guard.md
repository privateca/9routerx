## Fixed
- The GitLab PKCE exchange now applies the same SSRF guard to its base URL as the GitLab PAT path, and dials token/userinfo requests through the safe transport.

## Verification
- New regression test `TestHandlePKCEExchangeGitlab_RefusesInternalBaseURL` fails on main (internal server dialed) and passes with the fix; full `internal/handlers/oauth` package passes.
