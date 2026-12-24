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
        # Exercise this checkout's rebuilt libraries, not the CLI's released pin.
        grep -q 'github.com/tingly-dev/puresqlite ' go.mod || {
            echo "This CLI revision predates puresqlite/autodriver. Select a compatible cli_ref." >&2
            exit 1
        }
        backup=$(mktemp)
        cp go.mod "$backup"
        trap 'cp "$backup" go.mod; rm -f "$backup"' EXIT
        go mod edit -replace=github.com/tingly-dev/puresqlite=../puresqlite
        exe=cli-test$(go env GOEXE)
        go build -o "$exe" ./cli/tingly-box
        sh "$fork/ci/smoke.sh" "./$exe"
        if [ "$os" = linux ]; then
            go build -tags=musl -ldflags="-s -w -I=$loader" -o cli-alpine ./cli/tingly-box
            docker run --rm -v "$PWD/cli-alpine:/cli:ro" -v "$fork/ci/smoke.sh:/smoke:ro" alpine:3.22 sh /smoke /cli
        fi ;;
    *) exit 1 ;;
esac
