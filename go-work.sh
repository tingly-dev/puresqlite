#!/bin/sh
# Run a Go command in an isolated workspace with the puresqlite fork.
set -eu
fork=$(cd "$(dirname "$0")" && pwd)
os=$(go env GOOS)
arch=$(go env GOARCH)
case "$os/$arch" in
    linux/amd64|linux/arm64|darwin/amd64|darwin/arm64|windows/amd64|windows/arm64) ;;
    *) echo "Unsupported puresqlite target: $os/$arch" >&2; exit 1 ;;
esac
work=$(mktemp "$PWD/.nocgo.XXXXXXXX")
trap 'rm -f "$work" "$work.sum"' EXIT
cp go.work "$work"
GOWORK=$work
if [ "$(go env GOHOSTOS)" = windows ]; then GOWORK=$(cygpath -w "$work"); fi
export GOWORK CGO_ENABLED=0
go work edit -use="$fork"
if [ "$os" = linux ]; then
    libc=${SQLITE_LIBC:-}
    if [ -z "$libc" ]; then
        libc=glibc
        if [ -f /etc/alpine-release ]; then libc=musl; fi
    fi
    case "$libc/$arch" in
        glibc/amd64) loader=/lib64/ld-linux-x86-64.so.2 ;;
        glibc/arm64) loader=/lib/ld-linux-aarch64.so.1 ;;
        musl/amd64) loader=/lib/ld-musl-x86_64.so.1 ;;
        musl/arm64) loader=/lib/ld-musl-aarch64.so.1 ;;
        *) echo "SQLITE_LIBC must be glibc or musl" >&2; exit 1 ;;
    esac
    # A command-line flag overrides GOFLAGS. Merge explicit flags so an
    # Alpine release with -ldflags "-s -w" still gets the musl loader.
    case "$1" in
        build|test|list|run|vet|install)
            command=$1
            shift
            tags=
            ldflags=
            remaining=$#
            while [ "$remaining" -gt 0 ]; do
                arg=$1
                shift
                remaining=$((remaining - 1))
                case "$arg" in
                    -tags|-ldflags)
                        [ "$remaining" -gt 0 ] || exit 2
                        arg="$arg=$1"
                        shift
                        remaining=$((remaining - 1)) ;;
                esac
                case "$arg" in
                    -tags=*) tags=${arg#*=} ;;
                    -ldflags=*) ldflags=${arg#*=} ;;
                    *) set -- "$@" "$arg" ;;
                esac
            done
            if [ "$libc" = musl ]; then tags=${tags:+$tags,}musl; fi
            if [ -n "$tags" ]; then set -- "-tags=$tags" "$@"; fi
            set -- "$command" "-ldflags=$ldflags -I=$loader" "$@" ;;
    esac
fi
go "$@"
