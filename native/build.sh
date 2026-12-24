#!/bin/sh
# Usage: native/build.sh linux amd64 [gnu|musl], darwin arm64, windows amd64 ...
set -eu
cd "$(dirname "$0")"
os=${1:-$(go env GOHOSTOS)}
arch=${2:-$(go env GOHOSTARCH)}
abi=${3:-gnu}
case "$arch" in
    amd64) cpu=x86_64 ;;
    arm64) cpu=aarch64 ;;
    *) echo "unsupported architecture: $arch" >&2; exit 1 ;;
esac
name=sqlite_${os}_$arch
case "$os/$abi" in
    linux/gnu|linux/musl)
        if [ "$abi" = musl ]; then
            name=${name}_musl
            target=$cpu-linux-musl
        else
            target=$cpu-linux-gnu.2.17
        fi
        ext=so
        set -- -fPIC -Wl,-z,relro,-z,now -DHAVE_USLEEP=1 -lm -pthread ;;
    darwin/gnu)
        target=$cpu-macos
        ext=dylib
        set -- -fPIC -DHAVE_USLEEP=1 ;;
    windows/gnu)
        target=$cpu-windows-gnu
        ext=dll
        set -- '-DSQLITE_API=__declspec(dllexport)' ;;
    *) echo "unsupported target: $os/$abi" >&2; exit 1 ;;
esac
version=v1.14.47
meta=$(go mod download -json github.com/mattn/go-sqlite3@$version)
echo "$meta" | grep -Fq '"Sum": "h1:jOBI62gS7nKeZv+as1oGEy0+1qISgXwH/QBlR6KbfIo="'
src=$(go env GOMODCACHE)/github.com/mattn/go-sqlite3@$version
# Mirror upstream defaults plus the CLI's sqlite_omit_load_extension.
zig cc -target "$target" -std=gnu99 -O2 -g0 -shared \
 -DSQLITE_ENABLE_RTREE -DSQLITE_THREADSAFE=1 \
 -DSQLITE_ENABLE_FTS3 -DSQLITE_ENABLE_FTS3_PARENTHESIS \
 -DSQLITE_TRACE_SIZE_LIMIT=15 -DSQLITE_OMIT_DEPRECATED \
 -DSQLITE_DEFAULT_WAL_SYNCHRONOUS=1 -DSQLITE_ENABLE_UPDATE_DELETE_LIMIT \
 -DSQLITE_OMIT_LOAD_EXTENSION "$src/sqlite3-binding.c" "$@" -o "$name.$ext"
# Zig links glibc compatibility objects containing local build paths even at -g0.
if [ "$os/$abi" = linux/gnu ]; then
    zig objcopy --strip-debug "$name.$ext" "$name.stripped"
    mv "$name.stripped" "$name.$ext"
fi
