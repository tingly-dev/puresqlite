#!/bin/sh
set -eu
cd "$(dirname "$0")"
version=v1.14.47
meta=$(go mod download -json github.com/mattn/go-sqlite3@$version)
echo "$meta" | grep -Fq '"Sum": "h1:jOBI62gS7nKeZv+as1oGEy0+1qISgXwH/QBlR6KbfIo="'
src=$(go env GOMODCACHE)/github.com/mattn/go-sqlite3@$version
target=$(go env GOHOSTOS)_$(go env GOHOSTARCH)
case "$target" in
 linux_amd64) ;;
 *) echo "unsupported host: $target" >&2; exit 1 ;;
esac
# Mirror the upstream default flags plus the CLI's sqlite_omit_load_extension.
${CC:-cc} -std=gnu99 -O2 -fPIC -shared -Wl,-z,relro,-z,now,-Bsymbolic-functions \
 -DSQLITE_ENABLE_RTREE -DSQLITE_THREADSAFE=1 -DHAVE_USLEEP=1 \
 -DSQLITE_ENABLE_FTS3 -DSQLITE_ENABLE_FTS3_PARENTHESIS \
 -DSQLITE_TRACE_SIZE_LIMIT=15 -DSQLITE_OMIT_DEPRECATED \
 -DSQLITE_DEFAULT_WAL_SYNCHRONOUS=1 -DSQLITE_ENABLE_UPDATE_DELETE_LIMIT \
 -DSQLITE_OMIT_LOAD_EXTENSION "$src/sqlite3-binding.c" -lm -pthread \
 -o "sqlite_$target.so"
