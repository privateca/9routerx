# 9RouterX 1.8.4 vs OmniRoute 3.8.55 vs 9Router 0.6.3 — gateway overhead (2026-12-16)

Hardware: AMD Ryzen 5 7600X 6-Core Processor, 12 cores, 47.2 GB RAM. Median of 3 runs, 500 requests per level, mock upstream with 5 ms latency. Rerun: `RUNS=3 CONCURRENCY=1,10,50,100 REQUESTS=500 WARMUP=100 bash benchmark/run_gateway_comparison.sh`.

| Metric | 9RouterX | OmniRoute | 9Router |
|---|---|---|---|
| Install size on disk (MB) | 54 | 2033 | 63 |
| startup_ms | 993 | 4457 | 4675 |
| rss_idle_mb | 6.6 | 10.9 | 6.1 |
| rss_peak_mb | 6.6 | 10.9 | 6.9 |
| nonstream_c1_rps | 10.8 | 1 | 72.5 |
| nonstream_c1_p50_ms | 81.3 | 350.9 | 12.7 |
| nonstream_c1_p95_ms | 171.7 | 367.1 | 19.4 |
| nonstream_c1_p99_ms | 232.6 | 9474.2 | 32.5 |
| nonstream_c1_ttft_avg_ms | n/a | n/a | n/a |
| nonstream_c1_failed | 0 | 8 | 0 |
| nonstream_c10_rps | 23.4 | 1 | 190 |
| nonstream_c10_p50_ms | 403.8 | 3501.8 | 50 |
| nonstream_c10_p95_ms | 719.3 | 12697.8 | 78.6 |
| nonstream_c10_p99_ms | 943.2 | 12718.8 | 101.4 |
| nonstream_c10_ttft_avg_ms | n/a | n/a | n/a |
| nonstream_c10_failed | 0 | 71 | 0 |
| nonstream_c50_rps | 14.8 | 0.9 | 192.4 |
| nonstream_c50_p50_ms | 2390.5 | 26659.3 | 249.8 |
| nonstream_c50_p95_ms | 4718 | 26695.2 | 389.1 |
| nonstream_c50_p99_ms | 5637.5 | 26709.7 | 412.4 |
| nonstream_c50_ttft_avg_ms | n/a | n/a | n/a |
| nonstream_c50_failed | 193 | 250 | 0 |
| nonstream_c100_rps | 11.3 | 0.4 | 188.4 |
| nonstream_c100_p50_ms | 4417.4 | 11210.9 | 510.1 |
| nonstream_c100_p95_ms | 9831.6 | 29450.1 | 713.6 |
| nonstream_c100_p99_ms | 10729 | 29902.1 | 906.9 |
| nonstream_c100_ttft_avg_ms | n/a | n/a | n/a |
| nonstream_c100_failed | 284 | 440 | 0 |
| stream_c1_rps | 11.6 | 1 | 75 |
| stream_c1_p50_ms | 73.3 | 351.1 | 12.4 |
| stream_c1_p95_ms | 154.2 | 366.1 | 18.3 |
| stream_c1_p99_ms | 269.7 | 9534.5 | 25.7 |
| stream_c1_ttft_avg_ms | 85.3 | 552.9 | 12.7 |
| stream_c1_failed | 0 | 8 | 0 |
| stream_c10_rps | 20.9 | 1 | 187.7 |
| stream_c10_p50_ms | 429 | 3501.7 | 50.3 |
| stream_c10_p95_ms | 831.8 | 12707.5 | 74.7 |
| stream_c10_p99_ms | 996.1 | 12735 | 87.1 |
| stream_c10_ttft_avg_ms | 462.7 | 4954.9 | 34.5 |
| stream_c10_failed | 0 | 70 | 0 |
| stream_c50_rps | 15.5 | 1 | 197 |
| stream_c50_p50_ms | 2263.8 | 26564.4 | 239.6 |
| stream_c50_p95_ms | 4269 | 26705.5 | 359.2 |
| stream_c50_p99_ms | 5081.3 | 26715.8 | 360.2 |
| stream_c50_ttft_avg_ms | 2223 | 22519.5 | 222.7 |
| stream_c50_failed | 223 | 222 | 0 |
| stream_c100_rps | 7.2 | 0.9 | 141.8 |
| stream_c100_p50_ms | 4392.9 | 27245.5 | 674.4 |
| stream_c100_p95_ms | 13330.6 | 29764.8 | 986.3 |
| stream_c100_p99_ms | 16335.7 | 29887.7 | 1027.7 |
| stream_c100_ttft_avg_ms | 5638.1 | 24735.1 | 581.2 |
| stream_c100_failed | 367 | 362 | 0 |
