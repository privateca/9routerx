#!/usr/bin/env bash
# Refresh the dated competitor snapshot and the generated docs that read it.
# Run from anywhere; the scheduled Competitor refresh workflow opens the PR.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# Native python/gh cannot read an MSYS /d/... path; pwd -W gives D:/... on Git
# Bash and is ignored on Linux, where the plain path is already native.
native_root="$(cd "$root" && { pwd -W 2>/dev/null || pwd; })"
file="$native_root/data/competitors.json"
today="${REFRESH_DATE:-$(date -u +%F)}"

python3 - "$file" "$today" <<'PY'
import json
import subprocess
import sys

path, today = sys.argv[1], sys.argv[2]
with open(path, encoding="utf-8") as fh:
    data = json.load(fh)

for slug, entry in data["competitors"].items():
    repo = entry.get("repo") or ""
    if not repo:
        continue  # hosted product with no comparable public repository
    stars = subprocess.check_output(
        ["gh", "api", f"repos/{repo}", "--jq", ".stargazers_count"], text=True
    ).strip()
    entry["stars"] = int(stars)
    # This run only re-checks stars. Keep "checked" (the catalog verification
    # date shown as "Last verified") untouched so it never claims more than was
    # audited.
    entry["starsChecked"] = today

data["starsChecked"] = today
with open(path, "w", encoding="utf-8", newline="\n") as fh:
    json.dump(data, fh, indent=2, ensure_ascii=False)
    fh.write("\n")
PY

cd "$root"
go run ./tools/sitegen/providercount -write
