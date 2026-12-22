## Fixed
- Creating or updating a connection now rejects a private, loopback or cloud-metadata `baseUrl` before it is stored, using the same rule as the probe path. Operator opt-ins for private networking still apply.

## Verification
- `TestCreateConnectionRejectsLoopbackBaseURL` and `TestUpdateConnectionRejectsLoopbackBaseURL` assert 400 and that no row was stored or changed; the create test goes red when the guard is removed.
