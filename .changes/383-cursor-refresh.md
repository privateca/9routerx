### Cursor: refresh the session token with DPoP

Cursor connections imported with a refresh token and a DPoP key now renew
themselves. The import handler stores `refreshToken` and `dpopJwk` alongside the
access token, decrypting Cursor's Safe Storage values when the local state
database is read, and the OAuth refresher exchanges `session_rt_…` tokens at
`api2.cursor.sh/auth/exchange_user_api_key` with a signed DPoP proof.
