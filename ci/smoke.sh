#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp" XDG_CACHE_HOME="$tmp/cache"
"$1" --config-dir "$tmp/config" provider add sqlite-check https://example.invalid dummy openai
test -s "$tmp/config/db/tingly.db"
"$1" --config-dir "$tmp/config" provider list > "$tmp/list"
grep -F sqlite-check "$tmp/list"
