#!/bin/sh
set -eu
export CGO_ENABLED=0
arch=$(go env GOHOSTARCH)
os=$(go env GOHOSTOS)
case "$arch" in
    amd64) loader=/lib/ld-musl-x86_64.so.1 ;;
    arm64) loader=/lib/ld-musl-aarch64.so.1 ;;
    *) exit 1 ;;
esac
case "$1" in
    driver)
        go test -count=1 ./...
        if [ "$os" = linux ]; then
            tmp=$(mktemp -d)
            trap 'rm -rf "$tmp"' EXIT
            go test -c -tags=musl -ldflags="-I=$loader" -o "$tmp/alpine.test" .
            docker run --rm -v "$tmp/alpine.test:/probe:ro" alpine:3.22 /probe -test.v
        fi ;;
    cli)
        fork=$PWD
        cd ../tingly-box
        exe=cli-test$(go env GOEXE)
        sh "$fork/go-work.sh" build -o "$exe" ./cli/tingly-box
        sh "$fork/ci/smoke.sh" "./$exe"
        if [ "$os" = linux ]; then
            SQLITE_LIBC=musl sh "$fork/go-work.sh" build -ldflags="-s -w" -o cli-alpine ./cli/tingly-box
            docker run --rm -v "$PWD/cli-alpine:/cli:ro" -v "$fork/ci/smoke.sh:/smoke:ro" alpine:3.22 sh /smoke /cli
        fi ;;
    *) exit 1 ;;
esac
