---
title: Gateway benchmark
order: 27
section: Under the Hood
---
# Gateway benchmark: 9RouterX vs OmniRoute vs 9Router

Measured on 2026-12-16 with the same OpenAI-compatible load against a local mock
upstream (5 ms fixed latency, unique payloads, no cache hits). Each gateway ran
500 requests per concurrency level at c1, c10, c50 and c100, in both streaming
and non-streaming modes, after 100 warm-up requests. The table shows the median
of 3 runs, non-streaming mode.

| Metric | 9RouterX 1.8.4 | OmniRoute 3.8.55 | 9Router 0.6.3 |
|---|---|---|---|
| Install size on disk | 54 MB | 2033 MB | 63 MB |
| Startup | 993 ms | 4457 ms | 4675 ms |
| Idle RSS | 6.6 MB | 10.9 MB | 6.1 MB |
| p50 at c1 | 81.3 ms | 350.9 ms | 12.7 ms |
| Throughput at c10 | 23.4 req/s | 1 req/s | 190 req/s |
| p50 at c10 | 403.8 ms | 3501.8 ms | 50 ms |
| Throughput at c50 | 14.8 req/s | 0.9 req/s | 192.4 req/s |
| Failed at c50 (of 500) | 193 | 250 | 0 |
| Throughput at c100 | 11.3 req/s | 0.4 req/s | 188.4 req/s |
| p50 at c100 | 4417.4 ms | 11210.9 ms | 510.1 ms |
| Failed at c100 (of 500) | 284 | 440 | 0 |

Streaming results follow the same ordering. 9RouterX reached 20.9 req/s at c10
with no failures, then 15.5 req/s at c50 (223 failed) and 7.2 req/s at c100 (367
failed); 9Router reached 187.7, 197 and 141.8 req/s with no failures; OmniRoute
stayed near 1 req/s with 70, 222 and 362 failures at c10, c50 and c100 (and 8 at
c1).

## What the numbers say

- **9RouterX wins cold start and footprint:** fastest startup (993 ms versus
  4457 ms and 4675 ms) and the smallest install on disk (54 MB versus 63 MB and
  2033 MB). Idle RSS is close to 9Router (6.6 MB versus 6.1 MB) and lower than
  OmniRoute (10.9 MB).
- **9Router wins sustained throughput:** 190 req/s at c10 and 188.4 req/s at
  c100 with zero failures, versus 23.4 and 11.3 req/s for 9RouterX.
- **9RouterX does not sustain c50/c100 in this default setup:** 193 and 284 of
  500 non-streaming requests failed at c50 and c100 (timeouts or 5xx). At c10 it
  had no failures. Treat the high-concurrency numbers as a queueing limit of the
  default configuration, not as a hardware ceiling.
- **OmniRoute is the heaviest and slowest here:** about 2 GB installed, 4.5 s
  startup, roughly 1 req/s at every level, and failures at every level (8 at c1
  rising to 440 at c100, non-streaming).

## Reproduce and raw data

From the repository root:
`REQUESTS=500 WARMUP=100 bash benchmark/run_gateway_comparison.sh`.
The median summary table (streaming and non-streaming, all metrics) is in
[SUMMARY.md](https://github.com/yanstd888/9routerx/blob/main/benchmark/results/2026-12-16/SUMMARY.md).
Per-run JSON and the environment record stay local; raw results are not
committed.

Hardware: AMD Ryzen 5 7600X (12 cores), 47.2 GB RAM, Windows 11, Go 1.27.5,
Node.js 26.8.1. Versions: 9RouterX 1.8.4 (latest on npm at run time), OmniRoute
3.8.55, 9Router 0.6.3. This is a mock-upstream measurement of gateway overhead,
not a live-provider test; absolute numbers will differ on other hardware and
with other gateway settings.
