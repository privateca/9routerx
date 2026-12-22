harden(media): release the dial response body defensively on a failed Gemini Live dial

`liveSTTSession.run` discarded the `*http.Response` returned by
gorilla/websocket's `DialContext` on failure. In the pinned gorilla version the
connection is already closed on a non-101 handshake and the returned body owns
no resource, so this is not a leak fix today - it is defensive hygiene that
keeps the failure path correct if the dialer's behaviour changes. The response
body is now closed before returning the 502, and the code comment says why.
