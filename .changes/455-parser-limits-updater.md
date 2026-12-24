## Fixed

- Cursor protobuf parsing no longer panics on malformed frames: the length-delimited boundary is checked against the bytes remaining after the length varint (uint64, before any int conversion) and varints over 64 bits / truncated varints are rejected — the 4-byte PoC `{0x0A,0x03,'a','b'}` now decodes to no field (GS-01).
- Cursor gzip/zlib/raw-deflate decompression, the frame decoder and the session trailer gunzip are capped (`ROUTER_CURSOR_MAX_FRAME`, default 16 MiB, clamped 1–64 MiB; 1 MiB for the session trailer); oversize frames are dropped and counted, the pending frame buffer and the whole Cursor stream are bounded, and `google.protobuf.Value` recursion is depth-limited (GS-02, GS-03, EX-01, EX-02).
- All scanner-lane upstreams and the shared SSE scanner read through a total-stream `io.LimitReader` (`MaxUpstreamBodyBytes`); the opencode bridge pending line buffer is capped (EX-02).
- Windsurf usage varints are capped at int32 before conversion, and the Meta protobuf parser checks byte lengths in uint64 against the remaining buffer (GS-07, GS-08).
- Self-update fsyncs the verified binary and directory, uses a single atomic rename with a hardlink `.old` fallback on POSIX, health-gates a restart when a `.old` fallback exists (restoring it if `/health` does not answer within 30 s), validates `Content-Range` on resumed downloads, refuses non-newer target versions unless `ROUTER_ALLOW_UPDATE_DOWNGRADE=1`, and clamps `AUTO_UPDATE_INTERVAL_HOURS` to 1–720 (F-09, F-10).

## Verification

- `go test -count=1 ./internal/proxy/... ./internal/updater/...`
- `golangci-lint run --new-from-rev origin/main ./internal/proxy/... ./internal/updater/...` — 0 issues
- New tests: `TestPbDecodeTruncatedLengthDoesNotPanic`, `TestPbReadVarintRejectsOverlong`, `TestCursorDecompressBombCapped`, `TestCursorDecodeFramesRejectsOversizeLength`, `TestCursorFramePumpDropsOversizePending`, `TestCursorDecodeAgentValueDepthCap`, `FuzzCursorPbDecode`, `TestGunzipSessionTrailerCapped`, `TestWindsurfUsageTokensCapped`, `TestProtoParseFieldsHugeLengthNoPanic`, `TestContentRangeMatches`, `TestPerformSelfUpdateRefusesDowngrade`, `TestRestoreOldBinary`, `TestWaitForReplacementHealthTimesOut`, `TestResumeRangeMismatchTruncatesPart`
