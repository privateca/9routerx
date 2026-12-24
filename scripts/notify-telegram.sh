#!/usr/bin/env bash
# 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
#
# Telegram release notification — format a message and post it to a group.
#
# Usage:
#   scripts/notify-telegram.sh --tag v1.9.11 --notes /tmp/notes.md
#   scripts/notify-telegram.sh --tag v1.9.11 --notes notes.md --dry-run
#
# Environment (secrets in CI):
#   TELEGRAM_BOT_TOKEN   token from @BotFather
#   TELEGRAM_CHAT_ID     target group id, e.g. -1001234567890
#
# --dry-run prints the message and exits 0 without sending, so the format can
# be checked locally before a tag ever exists.

set -euo pipefail

TAG=""
NOTES_FILE=""
DRY_RUN=0
ENTRIES=12

usage() {
  sed -n '3,16p' "$0" | sed 's/^# \{0,1\}//'
}

while [ $# -gt 0 ]; do
  case "$1" in
    --tag)     TAG="$2"; shift 2 ;;
    --notes)   NOTES_FILE="$2"; shift 2 ;;
    --entries) ENTRIES="$2"; shift 2 ;;
    --dry-run) DRY_RUN=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "notify-telegram: unknown argument $1" >&2; exit 2 ;;
  esac
done

if [ -z "$TAG" ]; then
  echo "notify-telegram: --tag is required" >&2
  exit 2
fi
if [ -z "$NOTES_FILE" ]; then
  echo "notify-telegram: --notes is required" >&2
  exit 2
fi

# urlencode percent-encodes stdin as application/x-www-form-urlencoded data.
#
# curl's --data-urlencode does this too, but only for values it receives as
# arguments, which is precisely the path that cannot carry UTF-8 on Git Bash.
# Encoding here, over a pipe, keeps the bytes out of argv entirely.
#
# Bytes outside the RFC 3986 unreserved set become %XX triplets, so the
# multibyte characters in an emoji pass through byte by byte — which is what
# Telegram's form parser expects. Newlines become %0A rather than being read as
# a field separator, and a literal `%` in a changelog entry becomes %25 rather
# than corrupting everything after it.
urlencode() {
  perl -0 -ne '
    # Read as bytes, not characters: a UTF-8 sequence must be escaped one byte
    # at a time, and letting perl decode it first would emit one triplet for
    # the whole codepoint.
    binmode STDOUT;
    s/([^A-Za-z0-9\-_.~])/sprintf("%%%02X", ord($1))/ge;
    print;
  '
}

# Telegram rejects a message over 4096 UTF-8 characters. The release notes are
# frequently longer than that on their own — one entry in this repository has
# been past 4000 characters — so the summary below is built to stay far under
# the limit rather than being cut at send time, which would slice mid-sentence
# and leave a dangling link.
MAX_LEN=4096

# The message lists the release's real entries, not just its category
# headings. The notes are walked as blocks: `## Fixed` / `### Performance`
# set the category for the bullets under them, a fragment's own title heading
# (`# perf(chat): …`) is an entry itself, `Verification` and `Notes` blocks
# are dropped (test commands and meta notes are not what users read on a
# phone), and a bullet's wrapped continuation lines are folded back onto one
# line. Every entry carries its category as a short prefix (`[Fixed] …`) and
# is clipped at 240 characters, so one long bullet cannot eat the message.
#
# When the whole CHANGELOG.md is passed (the --dry-run example in the docs),
# scanning stops at the second release heading (`## [v1.11.0] - …`), so only
# the newest release is listed instead of every release since v1.0.
summarize() {
  perl - "$NOTES_FILE" "$ENTRIES" <<'PERL'
use strict;
use warnings;
use utf8;
binmode STDOUT, ':encoding(UTF-8)';

sub clean {
  my ($text) = @_;
  $text =~ s/`//g;
  $text =~ s/\*\*//g;
  $text =~ s/\s+/ /g;
  $text =~ s/^\s+|\s+$//g;
  return $text;
}

my ($file, $limit) = @ARGV;
open my $fh, '<:encoding(UTF-8)', $file or exit 0;
my @lines = <$fh>;
close $fh;
s/\r?\n$// for @lines;

my %categories = map { lc($_) => $_ } qw(Added Changed Fixed Removed Performance Security Deprecated);
my %ignored = map { lc($_) => 1 } qw(Verification Notes);

my @entries;
my $category = '';
my $skip = 0;
my $i = 0;
while ($i < @lines) {
  my $line = $lines[$i];
  if ($line =~ /^#{1,6}\s+(.+?)\s*$/) {
    my $title = $1;
    if (exists $categories{lc $title}) {
      $category = $categories{lc $title};
      $skip = 0;
    } elsif (exists $ignored{lc $title}) {
      $category = '';
      $skip = 1;
    } elsif ($title =~ /^(?:Changelog|\[[^\]]+\])/) {
      # A release heading (`## [v1.12.0] - 2026-12-23`) marks the start of the
      # section; a second one means the previous release begins — stop there.
      $skip = 1;
      last if @entries;
    } else {
      # A fragment's own title (`# perf(chat): …`) is the entry.
      $skip = 0;
      $category = '';
      my $text = clean($title);
      push @entries, $text if length $text;
    }
    $i++;
    next;
  }
  if ($line =~ /^\s*[-*]\s+(.*)$/) {
    my $text = $1;
    my $j = $i + 1;
    while ($j < @lines) {
      my $cont = $lines[$j];
      last if $cont !~ /^\s+\S/ || $cont =~ /^\s*(?:[-*]|#)/;
      (my $trimmed = $cont) =~ s/^\s+|\s+$//g;
      $text .= ' ' . $trimmed;
      $j++;
    }
    $i = $j;
    next if $skip;
    $text = clean($text);
    next unless length $text;
    $text = "[$category] $text" if $category ne '';
    push @entries, $text;
    next;
  }
  $i++;
}

my $more = 0;
if ($limit > 0 && @entries > $limit) {
  $more = @entries - $limit;
  splice @entries, $limit;
}
for my $entry (@entries) {
  if (length($entry) > 240) {
    $entry = substr($entry, 0, 240);
    $entry =~ s/\s+\S*$//;
    $entry .= '…';
  }
  print "• $entry\n";
}
print "• … and $more more in the release notes\n" if $more > 0;
PERL
}

entries="$(summarize)"
if [ -z "$entries" ]; then
  # A release with no headings at all (a commit-log fallback, say) still deserves
  # a notification; the first few list items are better than an empty body.
  entries="$(grep -E '^[-*] ' "$NOTES_FILE" | head -"$ENTRIES" || true)"
fi

release_url="https://github.com/yanstd888/9routerx/releases/tag/${TAG}"
docker_image="${DOCKER_IMAGE:-ghcr.io/yanstd888/9routerx}"

# A prerelease must not read like a stable install: it is absent from `latest`,
# so anyone pulling `latest` still gets the previous version.
if echo "$TAG" | grep -q -- '-'; then
  headline="🧪 Experimental build — not on latest, and '9routerx update' will not offer it to a stable install."
else
  headline="✅ Stable release"
fi

# No Markdown markers here on purpose: this goes out as plain text (see the
# curl call below), so a `*` or a backtick would reach the group as a literal
# asterisk rather than as emphasis.
message="🚀 9routerx ${TAG}
${headline}
"
if [ -n "$entries" ]; then
  message="${message}
What's new:

${entries}
"
fi
message="${message}
Release notes: ${release_url}
    docker pull ${docker_image}:${TAG#v}"

# Telegram measures length in characters and rejects anything over 4096, so the
# cap has to be enforced on characters — trimming by line count is not enough,
# because a single changelog heading in this repository has run past 400
# characters on its own. Both dimensions are applied: characters first, then a
# final line trim so the cut lands on a boundary rather than mid-word.
#
# The links are re-attached after the cut. A truncated notice whose release URL
# was chopped off is the one failure that makes the message useless, and this
# path is exactly where that would happen.
if [ "${#message}" -gt "$MAX_LEN" ]; then
  budget=$((MAX_LEN - 300))
  kept="$(printf '%s\n' "$message" | head -c "$budget")"
  kept="$(printf '%s\n' "$kept" | sed -E '$ s/[^ ]*$//')"
  message="${kept}

… more in the release notes

Release notes: ${release_url}
    docker pull ${docker_image}:${TAG#v}"
fi

if [ "$DRY_RUN" -eq 1 ]; then
  printf '%s\n' "$message"
  echo "--- (dry run, ${#message} chars, limit ${MAX_LEN}) ---" >&2
  exit 0
fi

if [ -z "${TELEGRAM_BOT_TOKEN:-}" ] || [ -z "${TELEGRAM_CHAT_ID:-}" ]; then
  echo "notify-telegram: TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID must be set" >&2
  exit 1
fi

# Plain text, no parse_mode. The notes carry emoji and backticks, and Markdown
# mode would need every one of those escaped by hand — a mis-escape silently
# mangles the message rather than failing loudly, which is the wrong trade for
# a notification nobody is watching while it runs.
#
# The payload is built into a file rather than passed as curl arguments, because
# a bash variable holding non-ASCII cannot survive argv on Git Bash: it is
# transcoded to the ANSI code page on the way into curl, and Telegram answers
# `400 strings must be encoded in UTF-8` having received nothing at all.
# Measured against the live API: a variable of pure ASCII sends fine, and the
# same variable with an em-dash in it never does — not when read from a file,
# not from printf, not written as a literal, every construction failing the
# same way. The file path behaves identically on the ubuntu-latest runner, so
# there is no platform branch to take here.
#
# urlencode percent-encodes the bytes for us. Escaping them by hand would mean
# accounting for every `&`, `=` and `%` in a changelog entry, and one miss
# there corrupts the message rather than failing visibly.
payload_file="$(mktemp)"
{
  # `&` separates the fields, not a newline. Telegram's form parser ignores a
  # newline-separated body and answers "message text is empty" while the
  # request itself looks perfectly formed — the same bytes that succeed here
  # are rejected when the separators become newlines.
  printf 'chat_id=%s&' "$(printf '%s' "$TELEGRAM_CHAT_ID" | urlencode)"
  printf 'text=%s&' "$(printf '%s' "$message" | urlencode)"
  printf 'disable_web_page_preview=true'
  # message_thread_id keeps the notice inside one topic when the group has
  # Topics enabled; without it Telegram files the message under a fresh
  # "Messages" topic that members may never open. Omitted entirely when unset,
  # because an empty value is rejected differently from an absent one.
  if [ -n "${TELEGRAM_TOPIC_ID:-}" ]; then
    printf '&message_thread_id=%s' "$(printf '%s' "$TELEGRAM_TOPIC_ID" | urlencode)"
  fi
} > "$payload_file"

# --fail is deliberately NOT used. It aborts curl on a 4xx and hands back exit
# 22 instead of the body, which loses Telegram's own error description — the
# one line that says whether the token, the chat id or the topic id was
# wrong. Reading the body and branching on it keeps that message and lets this
# script own the exit status: a failed notification must look like a failed
# notification in the job log, not like a curl transport error.
response="$(curl -sS --max-time 20 \
  -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
  --data-binary "@${payload_file}" \
  -H 'Content-Type: application/x-www-form-urlencoded')" || {
    echo "notify-telegram: could not reach the Telegram API" >&2
    exit 1
  }
rm -f "$payload_file"

echo "$response"
case "$response" in
  *'"ok":true'*) echo "notify-telegram: sent ${TAG}" >&2 ;;
  *)             echo "notify-telegram: Telegram rejected the message" >&2; exit 1 ;;
esac