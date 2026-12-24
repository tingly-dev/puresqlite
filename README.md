# puresqlite

An opt-in database/sql replacement for the subset of mattn/go-sqlite3 used by
Tingly Box. It deliberately keeps the upstream module path and driver name
`sqlite3` so a Go workspace can switch both GORM and raw SQL imports together.
It implements its own purego bindings and reuses upstream timestamp layouts,
scan types and the SQLite amalgamation. It does not implement all mattn APIs.

## Build and test

The first binary target is **Linux amd64 with glibc 2.34 or later**. No C compiler or system
SQLite installation is required to consume the checked-in shared object.
The executable needs an executable cache or temporary directory at runtime.
Set XDG_CACHE_HOME to an absolute, trusted private directory if needed.
On first use, the driver extracts the embedded library under
`$XDG_CACHE_HOME/puresqlite` (default `~/.cache/puresqlite`), keyed by SHA-256.
It checks the cached content before loading. With a read-only home it loads from a private temporary directory and unlinks the file immediately. The library stays loaded until exit.

```sh
CGO_ENABLED=0 go test ./...
# Rebuild the shared object on the target host with a C compiler
./native/build.sh
```

The build script verifies the Go module checksum for mattn/go-sqlite3
v1.14.47 (SQLite 3.53.2) and disables extension loading. See LICENSE for
upstream Go code. SQLite itself is in the public domain.

## Tingly Box

Keep this checkout beside tingly-box. In tingly-box run:

```sh
./build/nocgo.sh build -o ./tingly-box ./cli/tingly-box
./build/nocgo.sh test ./internal/db ./projects/internal/db ./ai/quota ./internal/server/module/codeximport ./cli/tingly-box
./build/nocgo-smoke.sh
```

The smoke test needs a C toolchain to build the comparison CLI. The default
Tingly Box workspace still resolves upstream mattn/go-sqlite3.

Supported DSN options include _busy_timeout, _foreign_keys, _journal_mode
and _txlock. Use file: URIs for SQLite URI options. Prepared queries accept
one statement. Exec accepts batches. Custom functions, hooks, extensions and
the upstream driver's full public API are outside this initial CLI scope.
