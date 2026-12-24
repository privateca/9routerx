#!/usr/bin/env bash
# 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
#
# Self-test for scripts/notify-telegram.sh --dry-run. Feeds the script a
# fixture in the shape release.yml produces (the CHANGELOG section for a tag:
# category headings with bullets, Verification blocks, and a title-style
# fragment heading) and asserts the notice carries the entry details instead of
# bare category headings.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NOTIFY="${SCRIPT_DIR}/notify-telegram.sh"
FIXTURE="$(mktemp)"
trap 'rm -f "$FIXTURE"' EXIT

cat > "$FIXTURE" <<'MD'
## Fixed

- `GET /api/keys` now returns each key's `planId`, so a Save in the key modal
  no longer detaches the plan from the key and its budget.

## Verification

- `go test ./internal/handlers/dashboard/ -run TestApiKeyListingCarriesPlanID`

### Performance

- Per-key usage counters are batched: one UPDATE per key per second instead of
  one SQLite write per request on the auth hot path.

# perf(syncbundle): batch-load combos once instead of per-entry lookups

Some paragraph that is not a bullet.

### Added

- A deliberately long entry that keeps going past the two hundred and forty
  character clip point so the summarizer has to trim it at a word boundary
  without splitting a multi-byte character — it keeps adding words and more
  words until the notice stops it, and this final tail SENTINEL_TAIL must not
  reach the message.

## [v1.11.0] - 2026-12-22

## Fixed
- An older release entry that must not appear in the notice.
MD

fail() { echo "notify-telegram-test: FAIL: $*" >&2; exit 1; }
pass() { echo "notify-telegram-test: ok: $*"; }

out="$(bash "$NOTIFY" --tag v1.12.0 --notes "$FIXTURE" --dry-run 2>/dev/null)"

case "$out" in
  *"• [Fixed] GET /api/keys now returns each key's planId, so a Save in the key modal no longer detaches the plan from the key and its budget."*)
    pass "Fixed entry detail, continuation folded onto one line" ;;
  *) fail "Fixed entry detail missing:\n$out" ;;
esac

case "$out" in
  *"• [Performance] Per-key usage counters are batched: one UPDATE per key per second instead of one SQLite write per request on the auth hot path."*)
    pass "Performance entry detail" ;;
  *) fail "Performance entry detail missing" ;;
esac

case "$out" in
  *"• perf(syncbundle): batch-load combos once instead of per-entry lookups"*)
    pass "title-style heading becomes an entry" ;;
  *) fail "title-style heading entry missing" ;;
esac

case "$out" in
  *"Verification"*) fail "Verification section leaked into the message" ;;
  *) pass "Verification section skipped" ;;
esac

case "$out" in
  *"Some paragraph"*) fail "plain paragraph leaked into the message" ;;
  *) pass "plain paragraphs ignored" ;;
esac

case "$out" in
  *"older release entry"*) fail "scanned past the current release into an older one" ;;
  *) pass "scan stops at the previous release heading" ;;
esac

case "$out" in
  *"SENTINEL_TAIL"*) fail "long entry was not clipped at 240 characters" ;;
  *) pass "long entry clipped" ;;
esac

case "$out" in
  *"Release notes: https://github.com/yanstd888/9routerx/releases/tag/v1.12.0"*)
    pass "release link present" ;;
  *) fail "release link missing" ;;
esac

case "$out" in
  *"docker pull ghcr.io/yanstd888/9routerx:1.12.0"*) pass "docker line present" ;;
  *) fail "docker line missing" ;;
esac

# Telegram rejects a message over 4096 characters; --dry-run prints the
# measured length on stderr.
len="$(bash "$NOTIFY" --tag v1.12.0 --notes "$FIXTURE" --dry-run 2>&1 >/dev/null | sed -nE 's/.*dry run, ([0-9]+) chars.*/\1/p')"
[ -n "$len" ] || fail "could not read the dry-run length"
[ "$len" -le 4096 ] || fail "message is $len chars, over the 4096 limit"
pass "message length ${len} <= 4096"

# A prerelease tag keeps its experimental banner.
pre="$(bash "$NOTIFY" --tag v1.12.0-exp.1 --notes "$FIXTURE" --dry-run 2>/dev/null)"
case "$pre" in
  *"Experimental build"*) pass "prerelease banner present" ;;
  *) fail "prerelease banner missing" ;;
esac

echo "notify-telegram-test: all checks passed"
