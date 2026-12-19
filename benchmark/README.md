# 9RouterX Benchmarks
How 9RouterX's performance numbers were produced, and how to reproduce them.
This is the method page behind any "faster / lighter" claim made elsewhere — a
claim without a run behind it should not be repeated.
**Current published run:** 9RouterX, OmniRoute and 9Router in front of a mock
OpenAI-compatible upstream, driven by the native Go runner. The reproducible
harness is `run_gateway_comparison.sh`; results and raw tables are in
[RESULTS.md](RESULTS.md).
## What was measured
- **Throughput** (RPS) and **latency** (avg / p50 / p95 / p99) across the
  concurrency levels the gateway harness runs (default 1, 10, 50, 100).
- **Streaming and non-streaming** `/v1/chat/completions`.
- **Memory** (RSS) and **binary size** and **startup time**.
## Method
- **Upstream:** a mock OpenAI-compatible server with 5ms simulated latency
  (`mock_upstream.go`), so results are reproducible without a real provider.
- **Shared state:** each gateway gets a fresh data directory and SQLite
  database (WAL mode) for auth and model resolution, so the comparison is not a
  database artifact.
- **Tooling:** the zero-dependency native Go runner (`runner.go`) for the
  gateway comparison, and `hey` for the historical shell comparison.
- **Cache check:** the mock hit counter is reset once before each streaming
  mode. After that mode finishes, the mock's hits are compared with the
  runner's successes aggregated across all concurrency levels. A run is
  rejected when the mock saw fewer requests than the runner counted as
  successful. Extra mock hits (a gateway retry, or a client that timed out
  after the upstream answered) are logged, not treated as caching.
- **Not a live-provider test.** A live run measures the upstream as much as the
  gateway, so it is deliberately excluded from the headline numbers. There is a
  separate `live_provider_smoke.py` for a functional smoke, not for performance.
## How to reproduce
The zero-dependency path (no `hey`, no Node.js build needed):
```bash
go run ./benchmark
```
The `hey` comparison (spins up mock upstream, temp DB, both servers):
```bash
bash benchmark/run_comparison.sh
```
Full command-by-command reproduction is in
[RESULTS.md → How to Reproduce](RESULTS.md#how-to-reproduce).
## Limitations
- A mock upstream measures the gateway's overhead, not real provider latency.
  Real-world end-to-end latency is dominated by the upstream.
- The comparison targets three self-hosted gateways on one machine at one
  point in time; treat the ratios as indicative, not a contract.
- No GPU / model inference time is included — the upstream returns immediately.
## Related
- [Architecture](../wiki/architecture.html) — the runtime layout being measured.
- [Token Saver](../wiki/token-saver.html) — the compression suite; savings there
  are workload-dependent and should be measured on your own traffic.
