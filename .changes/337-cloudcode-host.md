## Fixed

- `gemini-cli` and `antigravity` chat now target
  `cloudcode-pa.googleapis.com`, the current Cloud Code host, instead of the
  legacy `daily-cloudcode-pa.googleapis.com` prefix.

## Notes

- The `daily-` host is kept where it is deliberate: Antigravity usage RPCs
  (the dashboard needs DAILY's real reset times) and the MITM interception
  map (the desktop client still resolves that host).
