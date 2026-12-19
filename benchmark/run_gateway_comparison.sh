#!/usr/bin/env bash
# 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
# Reproducible gateway-overhead benchmark: 9RouterX vs OmniRoute vs 9Router (decolua).
# Method and fairness rules: BENCHMARK-GATEWAYS.md
# Run from the 9routerx repo root:  bash benchmark/run_gateway_comparison.sh
#
# Requires: go, node + npm, curl, python3, ps. Optional: taskset.
# Requires B1-B4 from the spec (mock /__stats, runner -json/-unique/-warmup).
set -euo pipefail

# Pinned releases, never "latest": a moving version makes runs incomparable.
: "${NINEROUTERX_VERSION:=1.8.4}"
: "${OMNIROUTE_VERSION:=3.8.55}"
: "${NINEROUTER_VERSION:=0.6.3}"   # decolua/9router on npm
: "${GATEWAYS:=9routerx omniroute 9router}"
: "${RUNS:=3}"
: "${REQUESTS:=2000}"
: "${CONCURRENCY:=1,10,50,100}"
: "${WARMUP:=200}"
: "${TIMEOUT:=120s}"     # per-request client timeout (Go duration); generous so slow gateways are measured, not counted as errors
: "${MOCK_PORT:=20199}"
: "${X_PORT:=20131}"
: "${O_PORT:=20132}"
: "${N_PORT:=20133}"
: "${GATEWAY_CPUS:=}"   # e.g. "0-1"  (only when the machine has >= 4 cores)
: "${LOADGEN_CPUS:=}"   # e.g. "2-3"
: "${ADMIN_PASSWORD:=bench-$(date +%s)}"
: "${RESULTS_DAY:=$(date -u +%F)}"   # override to keep a trial run out of the published results dir

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$REPO_ROOT"
DAY="$RESULTS_DAY"
OUT_DIR_MSYS="$REPO_ROOT/benchmark/results/$DAY"
mkdir -p "$OUT_DIR_MSYS"
OUT_DIR="$(cd "$OUT_DIR_MSYS" && (pwd -W 2>/dev/null || pwd))"
OUT_DIR_NATIVE="$OUT_DIR"
TOOLS="$(mktemp -d "$OUT_DIR_NATIVE/tools-XXXXXX")"

MOCK_PID=""; GW_PID=""; SAMPLER_PID=""
cleanup() {
  for p in "$SAMPLER_PID" "$GW_PID" "$MOCK_PID"; do
    [ -n "$p" ] && kill_tree "$p" 2>/dev/null || true
  done
  rm -rf "$TOOLS"
}
trap cleanup EXIT

log() { printf '\033[1;34m[bench]\033[0m %s\n' "$*" >&2; }
die() { printf '\033[1;31m[bench] %s\033[0m\n' "$*" >&2; exit 1; }

pin() { # pin <cpus> <cmd...>
  local cpus="$1"; shift
  if [ -n "$cpus" ] && command -v taskset >/dev/null; then taskset -c "$cpus" "$@"; else "$@"; fi
}

descendants() { # all pids in the tree rooted at $1
  local pid="$1" kids c
  echo "$pid"
  # GNU ps first; MSYS/Windows ps has no -o, so fall back to its table.
  kids=$(ps -o pid= --ppid "$pid" 2>/dev/null) ||
    kids=$(ps -W 2>/dev/null | awk -v p="$pid" '$2 == p { print $1 }')
  for c in $kids; do descendants "$c"; done
}
kill_tree() { for p in $(descendants "$1" | sort -rn); do kill "$p" 2>/dev/null || true; done; }
rss_kb() { # resident KB of one pid, 0 when the platform hides it
  local r
  r=$(ps -o rss= -p "$1" 2>/dev/null) && { echo "${r:-0}"; return; }
  if [ -r "/proc/$1/statm" ]; then awk '{ print $2 * 4 }' "/proc/$1/statm" 2>/dev/null || echo 0
  else echo 0; fi
}
rss_mb() { # summed RSS of the process tree, MB
  local total=0 r
  for p in $(descendants "$1"); do r=$(rss_kb "$p"); total=$((total + ${r:-0})); done
  python3 -c "print(round($total/1024,1))" 2>/dev/null || awk -v k="$total" 'BEGIN{printf "%.1f\n", k/1024}'
}

now_ms() { python3 -c 'import time;print(int(time.time()*1000))'; }

wait_ready() { # wait_ready <url> <timeout_s>  -> prints ms waited
  local url="$1" t="$2" start; start=$(now_ms)
  for _ in $(seq 1 $((t * 20))); do
    if curl -fsS -o /dev/null "$url" 2>/dev/null; then echo $(( $(now_ms) - start )); return 0; fi
    sleep 0.05
  done
  return 1
}

mock_hits()  { curl -fsS "http://127.0.0.1:$MOCK_PORT/__stats" | python3 -c 'import sys,json;print(json.load(sys.stdin)["hits"])'; }
mock_reset() { curl -fsS -X POST "http://127.0.0.1:$MOCK_PORT/__reset" >/dev/null; }

# ---------------------------------------------------------------- install
pkg_of() { case "$1" in 9routerx) echo 9routerx;; omniroute) echo omniroute;; 9router) echo 9router;; esac; }
ver_of() { case "$1" in 9routerx) echo "$NINEROUTERX_VERSION";; omniroute) echo "$OMNIROUTE_VERSION";; 9router) echo "$NINEROUTER_VERSION";; esac; }
port_of() { case "$1" in 9routerx) echo "$X_PORT";; omniroute) echo "$O_PORT";; 9router) echo "$N_PORT";; esac; }
bin_of() { echo "$TOOLS/$1/node_modules/.bin/$(pkg_of "$1")"; }

install_pkgs() {
  : >"$TOOLS/versions.tsv"
  for gw in $GATEWAYS; do
    log "Installing $(pkg_of "$gw")@$(ver_of "$gw") from npm"
    npm install --silent --no-audit --no-fund --prefix "$TOOLS/$gw" "$(pkg_of "$gw")@$(ver_of "$gw")" >&2
    printf '%s\t%s\t%s\n' "$gw" \
      "$(node -p "require('$TOOLS/$gw/node_modules/$(pkg_of "$gw")/package.json').version")" \
      "$(du -sb "$TOOLS/$gw/node_modules" | cut -f1)" >>"$TOOLS/versions.tsv"
  done
}

# ---------------------------------------------------------------- start
# Each start_* sets GW_PID and READY_MS. Data dir is fresh per run.
start_9routerx() {
  local data; data=$(mktemp -d "$OUT_DIR_NATIVE/9routerx-data-XXXXXX")
  PORT="$X_PORT" DATA_DIR="$data" INITIAL_PASSWORD="$ADMIN_PASSWORD" \
  ALLOW_PRIVATE_PROVIDER_URLS=true \
    pin "$GATEWAY_CPUS" "$(bin_of 9routerx)" >"$OUT_DIR/9routerx.log" 2>&1 &
  GW_PID=$!
  READY_MS=$(wait_ready "http://127.0.0.1:$X_PORT/health" 60) || die "9routerx did not become ready"
}

start_omniroute() {
  local data; data=$(mktemp -d "$OUT_DIR_NATIVE/omniroute-data-XXXXXX")
  PORT="$O_PORT" DATA_DIR="$data" NODE_ENV=production \
  INITIAL_PASSWORD="$ADMIN_PASSWORD" REQUIRE_API_KEY=false \
  LIVE_WS_PORT=$((O_PORT + 2)) QUOTA_PANEL_PORT=$((O_PORT + 3)) \
  OMNIROUTE_SERVER_HOST=127.0.0.1 \
  OMNIROUTE_ALLOW_LOCAL_PROVIDER_URLS=true OMNIROUTE_ALLOW_PRIVATE_PROVIDER_URLS=true \
    pin "$GATEWAY_CPUS" "$(bin_of omniroute)" serve --port "$O_PORT" --no-open \
    >"$OUT_DIR/omniroute.log" 2>&1 &
  GW_PID=$!
  READY_MS=$(wait_ready "http://127.0.0.1:$O_PORT/api/health" 120) || die "omniroute did not become ready"
}

start_9router() {
  local data; data=$(mktemp -d "$OUT_DIR_NATIVE/9router-data-XXXXXX")
  PORT="$N_PORT" DATA_DIR="$data" NODE_ENV=production INITIAL_PASSWORD="$ADMIN_PASSWORD" \
    pin "$GATEWAY_CPUS" "$(bin_of 9router)" -p "$N_PORT" -H 127.0.0.1 -n --skip-update >"$OUT_DIR/9router.log" 2>&1 &
  GW_PID=$!
  READY_MS=$(wait_ready "http://127.0.0.1:$N_PORT/api/health" 120) || die "9router did not become ready"
}

# ---------------------------------------------------------------- setup
# Each setup_* must print exactly: KEY=<client key>  and  MODEL=<model id>
# The provider must be OpenAI-compatible with base URL http://127.0.0.1:$MOCK_PORT/v1
# 9RouterX and 9Router share the same dashboard API shape.
setup_9family() {
  local base="$1" jar node key
  jar=$(mktemp)
  curl -fsS -c "$jar" -X POST "$base/api/auth/login" \
    -H 'Content-Type: application/json' -d "{\"password\":\"$ADMIN_PASSWORD\"}" >/dev/null
  node=$(curl -fsS -b "$jar" -X POST "$base/api/provider-nodes" \
    -H 'Content-Type: application/json' \
    -d "{\"name\":\"bench-mock\",\"prefix\":\"bench\",\"apiType\":\"chat\",\"baseUrl\":\"http://127.0.0.1:$MOCK_PORT/v1\",\"type\":\"openai-compatible\"}" |
    python3 -c 'import json,sys;print(json.load(sys.stdin)["node"]["id"])')
  curl -fsS -b "$jar" -X POST "$base/api/connections" \
    -H 'Content-Type: application/json' \
    -d "{\"provider\":\"$node\",\"authType\":\"apikey\",\"name\":\"bench-mock\",\"apiKey\":\"sk-mock\",\"priority\":1}" >/dev/null
  key="sk-bench-$(python3 -c 'import secrets;print(secrets.token_hex(16))')"
  curl -fsS -b "$jar" -X POST "$base/api/keys" \
    -H 'Content-Type: application/json' -d "{\"name\":\"bench\",\"key\":\"$key\"}" >/dev/null
  rm -f "$jar"
  echo "KEY=$key"
  echo "MODEL=bench/mock-model"
}

setup_9routerx() { setup_9family "http://127.0.0.1:$X_PORT"; }

setup_omniroute() {
  local base="http://127.0.0.1:$O_PORT" jar node conn
  jar=$(mktemp)
  curl -fsS -c "$jar" -X POST "$base/api/auth/login" \
    -H 'Content-Type: application/json' -d "{\"password\":\"$ADMIN_PASSWORD\"}" >/dev/null
  node=$(curl -fsS -b "$jar" -X POST "$base/api/provider-nodes" \
    -H 'Content-Type: application/json' \
    -d "{\"name\":\"bench-mock\",\"prefix\":\"bench\",\"apiType\":\"chat\",\"baseUrl\":\"http://127.0.0.1:$MOCK_PORT/v1\",\"type\":\"openai-compatible\"}" |
    python3 -c 'import json,sys;print(json.load(sys.stdin)["node"]["id"])')
  conn=$(curl -fsS -b "$jar" -X POST "$base/api/providers" \
    -H 'Content-Type: application/json' \
    -d "{\"provider\":\"$node\",\"url\":\"http://127.0.0.1:$MOCK_PORT/v1\",\"apiKey\":\"sk-mock\",\"name\":\"bench-mock\"}" |
    python3 -c 'import json,sys;d=json.load(sys.stdin);print(d.get("id") or d.get("connection",{}).get("id",""))')
  [ -n "$conn" ] && curl -fsS -b "$jar" -X PATCH "$base/api/providers/$conn" \
    -H 'Content-Type: application/json' -d '{"isActive":true}' >/dev/null
  curl -fsS -b "$jar" -X POST "$base/api/keys" \
    -H 'Content-Type: application/json' -d '{"name":"bench"}' >/dev/null
  rm -f "$jar"
  # OmniRoute masks API key values. With REQUIRE_API_KEY=false any bearer is
  # accepted, so the benchmark sends a fixed placeholder instead.
  echo "KEY=sk-bench-omniroute"
  echo "MODEL=bench/mock-model"
}

setup_9router() {
  local base="http://127.0.0.1:$N_PORT" jar node key
  jar=$(mktemp)
  curl -fsS -c "$jar" -X POST "$base/api/auth/login" \
    -H 'Content-Type: application/json' -d "{\"password\":\"$ADMIN_PASSWORD\"}" >/dev/null
  node=$(curl -fsS -b "$jar" -X POST "$base/api/provider-nodes" \
    -H 'Content-Type: application/json' \
    -d "{\"name\":\"bench-mock\",\"prefix\":\"bench\",\"apiType\":\"chat\",\"baseUrl\":\"http://127.0.0.1:$MOCK_PORT/v1\",\"type\":\"openai-compatible\"}" |
    python3 -c 'import json,sys;print(json.load(sys.stdin)["node"]["id"])')
  curl -fsS -b "$jar" -X POST "$base/api/providers" \
    -H 'Content-Type: application/json' \
    -d "{\"provider\":\"$node\",\"name\":\"bench-mock\",\"apiKey\":\"sk-mock\",\"providerSpecificData\":{\"baseUrl\":\"http://127.0.0.1:$MOCK_PORT/v1\"}}" >/dev/null
  key=$(curl -fsS -b "$jar" -X POST "$base/api/keys" \
    -H 'Content-Type: application/json' -d '{"name":"bench"}' |
    python3 -c 'import json,sys;print(json.load(sys.stdin)["key"])')
  rm -f "$jar"
  echo "KEY=$key"
  echo "MODEL=bench/mock-model"
}

# ---------------------------------------------------------------- measure
sample_peak() { # background sampler: writes max RSS MB to $1
  local pid="$1" out="$2" peak=0 cur
  while kill -0 "$pid" 2>/dev/null; do
    cur=$(rss_mb "$pid"); peak=$(awk -v a="$peak" -v b="$cur" 'BEGIN{print (a>b?a:b)}')
    echo "$peak" >"$out"; sleep 0.2
  done
}

run_load() { # run_load <base_url> <key> <model> <stream:true|false> <json_out>
  local hits successes failed
  mock_reset
  pin "$LOADGEN_CPUS" go run ./benchmark \
    -target "$1/v1/chat/completions" -key "$2" -model "$3" \
    -stream="$4" -unique -warmup 0 -timeout "$TIMEOUT" \
    -concurrency "$CONCURRENCY" -requests "$REQUESTS" -json "$5" >&2
  hits=$(mock_hits)
  read -r successes failed <<<"$(python3 -c "import json;r=json.load(open('$5'));print(sum(x['success'] for x in r), sum(x['failed'] for x in r))")"
  [ -n "$successes" ] && [ -n "$failed" ] || die "could not read success/failed counts from $5"
  # Fairness rule 4: fewer mock hits than successes means a retry, cache or
  # dedup answered part of the load, so the run is invalid. More hits than
  # successes is the opposite case: the mock finished a response after the
  # client had already given up (the gateway did not cancel upstream work).
  # That costs the gateway extra work and cannot inflate its result, so it is
  # recorded, not treated as an invalid run.
  if [ "$hits" -lt "$successes" ]; then
    die "INVALID RUN: mock saw $hits hits but runner counted $successes successes ($failed failures) — cache/dedup answered requests"
  fi
  if [ "$hits" -gt "$successes" ]; then
    log "note: $((hits - successes)) upstream responses completed after the client gave up (hits=$hits successes=$successes failures=$failed)"
  fi
}

bench_one() { # bench_one <name> <port> <run#>
  local name="$1" run="$3" base="http://127.0.0.1:$2" idle peak_file setup KEY MODEL
  log "[$name] run $run: start"
  "start_$name"
  sleep 10; idle=$(rss_mb "$GW_PID")
  setup=$("setup_$name"); KEY=$(sed -n 's/^KEY=//p' <<<"$setup"); MODEL=$(sed -n 's/^MODEL=//p' <<<"$setup")
  [ -n "$KEY" ] && [ -n "$MODEL" ] || die "[$name] setup did not print KEY= and MODEL="

  # smoke: one request must reach the mock exactly once
  mock_reset
  curl -fsS "$base/v1/chat/completions" -H "Authorization: Bearer $KEY" -H 'Content-Type: application/json' \
    -d "{\"model\":\"$MODEL\",\"messages\":[{\"role\":\"user\",\"content\":\"smoke $RANDOM\"}],\"stream\":false}" >/dev/null
  [ "$(mock_hits)" = "1" ] || die "[$name] smoke request did not reach the mock upstream"

  # warmup (discarded)
  pin "$LOADGEN_CPUS" go run ./benchmark -target "$base/v1/chat/completions" -key "$KEY" -model "$MODEL" \
    -stream=false -unique -timeout "$TIMEOUT" -concurrency 10 -requests "$WARMUP" >/dev/null

  peak_file=$(mktemp "$OUT_DIR/peak-XXXXXX"); sample_peak "$GW_PID" "$peak_file" & SAMPLER_PID=$!
  run_load "$base" "$KEY" "$MODEL" false "$OUT_DIR/$name-run$run-nonstream.json"
  run_load "$base" "$KEY" "$MODEL" true  "$OUT_DIR/$name-run$run-stream.json"
  kill "$SAMPLER_PID" 2>/dev/null || true; SAMPLER_PID=""

  python3 - "$OUT_DIR/$name-run$run.json" <<PY
import json,sys
json.dump({"gateway":"$name","run":$run,"startup_ms":$READY_MS,"rss_idle_mb":$idle,
  "rss_peak_mb":float(open("$peak_file").read().strip() or 0),
  "nonstream":json.load(open("$OUT_DIR/$name-run$run-nonstream.json")),
  "stream":json.load(open("$OUT_DIR/$name-run$run-stream.json"))}, open(sys.argv[1],"w"), indent=1)
PY
  kill_tree "$GW_PID"; GW_PID=""; sleep 3
}

# ---------------------------------------------------------------- main
command -v go >/dev/null || die "go is required"
command -v npm >/dev/null || die "npm is required"
install_pkgs

log "Starting mock upstream on :$MOCK_PORT (5ms latency)"
MOCK_PORT="$MOCK_PORT" go run ./benchmark mock >"$OUT_DIR/mock.log" 2>&1 &
MOCK_PID=$!
wait_ready "http://127.0.0.1:$MOCK_PORT/__stats" 60 >/dev/null || die "mock upstream failed"

read -r -a GW_LIST <<<"$GATEWAYS"
for run in $(seq 1 "$RUNS"); do
  # rotate the order each run so no gateway always goes first
  n=${#GW_LIST[@]}
  for i in $(seq 0 $((n - 1))); do
    gw=${GW_LIST[$(( (i + run - 1) % n ))]}
    bench_one "$gw" "$(port_of "$gw")" "$run"
  done
done
cp "$TOOLS/versions.tsv" "$OUT_DIR/versions.tsv"

python3 - "$OUT_DIR" <<PY
import json,os,platform,statistics as st,subprocess,sys
out=sys.argv[1]
def sh(c):
    try: return subprocess.check_output(c,shell=True,text=True).strip()
    except Exception: return None
gws="$GATEWAYS".split()
ver={};disk={}
for line in open(f"{out}/versions.tsv"):
    g,v,b=line.rstrip("\n").split("\t"); ver[g]=v; disk[g]=int(b)
env={"date_utc":"$DAY","os":platform.platform(),"cpu":sh("lscpu | sed -n 's/^Model name: *//p'"),
     "cores":os.cpu_count(),"mem_total":sh("free -h | awk '/Mem:/{print \$2}'"),
     "go":sh("go version"),"node":sh("node --version"),
     "versions":ver,"install_bytes":disk,
     "runs":$RUNS,"requests_per_level":$REQUESTS,"concurrency":"$CONCURRENCY","warmup":$WARMUP,
     "gateway_cpus":"$GATEWAY_CPUS","loadgen_cpus":"$LOADGEN_CPUS",
     "changed_env":{"9routerx":["PORT","DATA_DIR"],
        "omniroute":["PORT","DATA_DIR","NODE_ENV=production","INITIAL_PASSWORD","REQUIRE_API_KEY=false",
          "LIVE_WS_PORT","QUOTA_PANEL_PORT","OMNIROUTE_SERVER_HOST=127.0.0.1",
          "OMNIROUTE_ALLOW_LOCAL_PROVIDER_URLS=true","OMNIROUTE_ALLOW_PRIVATE_PROVIDER_URLS=true"],
        "9router":["PORT","DATA_DIR","NODE_ENV=production"]},
     "rerun":"RUNS=$RUNS CONCURRENCY=$CONCURRENCY REQUESTS=$REQUESTS WARMUP=$WARMUP TIMEOUT=$TIMEOUT RESULTS_DAY=$RESULTS_DAY bash benchmark/run_gateway_comparison.sh"}
if not env["cpu"]: env["cpu"]=sh('powershell.exe -NoProfile -Command "(Get-CimInstance Win32_Processor).Name"')
if not env["mem_total"]: env["mem_total"]=sh('powershell.exe -NoProfile -Command "\'{0:N1} GB\' -f ((Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory/1GB)"')
json.dump(env,open(f"{out}/env.json","w"),indent=1)
summary={}
for gw in gws:
    runs=[json.load(open(f"{out}/{gw}-run{r}.json")) for r in range(1,$RUNS+1)]
    s={k:st.median(r[k] for r in runs) for k in ("startup_ms","rss_idle_mb","rss_peak_mb")}
    s["rss_peak_mb"]=max(s["rss_peak_mb"],s["rss_idle_mb"])  # sampler can miss the peak; never report below idle
    for mode in ("nonstream","stream"):
        for i,lvl in enumerate(runs[0][mode]):
            c=lvl["concurrency"]
            for m in ("rps","p50_ms","p95_ms","p99_ms","ttft_avg_ms","failed"):
                if m=="ttft_avg_ms":
                    vals=[r[mode][i]["ttft_avg_ms"] for r in runs if r[mode][i].get("ttft_samples",0)>0]
                    s[f"{mode}_c{c}_{m}"]=st.median(vals) if vals else "n/a"
                else:
                    s[f"{mode}_c{c}_{m}"]=st.median(r[mode][i].get(m,0) for r in runs)
    summary[gw]=s
json.dump(summary,open(f"{out}/summary.json","w"),indent=1)
names={"9routerx":"9RouterX","omniroute":"OmniRoute","9router":"9Router"}
head=" vs ".join(f"{names[g]} {ver[g]}" for g in gws)
md=[f"# {head} — gateway overhead ({env['date_utc']})","",
    f"Hardware: {env['cpu']}, {env['cores']} cores, {env['mem_total']} RAM. Median of {env['runs']} runs, "
    f"{env['requests_per_level']} requests per level, mock upstream with 5 ms latency. Rerun: \`{env['rerun']}\`.","",
    "| Metric | "+" | ".join(names[g] for g in gws)+" |","|---"*(len(gws)+1)+"|",
    "| Install size on disk (MB) | "+" | ".join(str(round(disk[g]/1048576)) for g in gws)+" |"]
for k in summary[gws[0]]:
    md.append(f"| {k} | "+" | ".join(str(summary[g][k]) for g in gws)+" |")
open(f"{out}/SUMMARY.md","w").write("\n".join(md)+"\n")
print("\n".join(md))
PY
log "Done. Results in benchmark/results/$DAY/"
