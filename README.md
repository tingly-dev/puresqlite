# puresqlite

A purego implementation of the subset of mattn/go-sqlite3 used by Tingly Box.
Import `github.com/tingly-dev/puresqlite` to register the `puresqlite` driver.
For automatic selection, use the `autodriver` subpackage. Its `Name` constant
selects mattn's `sqlite3` with cgo and `puresqlite` without cgo. This avoids
colliding with the sqlite3 stub imported by GORM.

```go
import (
    "database/sql"

    "github.com/tingly-dev/puresqlite/autodriver"
)

// database/sql
db, err := sql.Open(autodriver.Name, dsn)
```

## GORM

The optional [GORM adapter](gorm/sqlite) is a separate Go module. It uses
the same driver selection as `autodriver` and keeps GORM out of the core
module's dependencies.

```sh
go get github.com/tingly-dev/puresqlite/gorm/sqlite@v0.3.0
```

Replace the `gorm.io/driver/sqlite` import to keep using `sqlite.Open(dsn)`.
The adapter only exposes `Open`.

```go
import (
    "github.com/tingly-dev/puresqlite/gorm/sqlite"
    "gorm.io/gorm"
)

db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
```

## Platforms

| OS | CPUs | Native library | Runtime |
| --- | --- | --- | --- |
| Linux | amd64, arm64 | .so | glibc, target baseline 2.17 |
| Alpine Linux | amd64, arm64 | _musl.so | musl |
| macOS | amd64, arm64 | .dylib | macOS system libraries |
| Windows | amd64, arm64 | .dll | Windows system libraries |

The executable embeds one library. It still uses the platform dynamic loader.
On first use the driver writes a SHA-256 named file under the user cache,
checks existing content and loads it by absolute path. Unix can fall back
to a private temporary directory if the cache cannot be written. The loader
must be allowed to map executable files there. Windows requires a writable
user cache. Hardened macOS apps may require signing the library with the
app's team identity. The CLI smoke test uses an unsigned development build.

## Tingly Box

From a Tingly Box checkout that imports autodriver, run:

```sh
CGO_ENABLED=0 go build -o tingly-box ./cli/tingly-box
CGO_ENABLED=1 go build -o tingly-box-cgo ./cli/tingly-box
GOOS=linux GOARCH=amd64 SQLITE_LIBC=musl ./build/cli-go.sh build -o tingly-box-alpine ./cli/tingly-box
```

For Alpine, the CLI wrapper selects both the musl build tag and ELF interpreter.

## Build and test

GitHub Actions builds all eight libraries from the pinned SQLite amalgamation
on pushes, pull requests and manual runs. A per-run Actions cache transfers the checksummed files to native runners
for driver and Tingly Box CLI tests. Manual runs can optionally upload
downloadable archives with upload_libraries. The Linux jobs also run inside plain Alpine containers. The CLI checkout
defaults to tingly-dev/tingly-box main. Manual runs accept a different cli_ref.
The workflow has read-only repository permissions and does not commit artifacts.

To refresh checked-in libraries, use Zig 0.14.1 and Go on Linux amd64:

```sh
for arch in amd64 arm64; do
  native/build.sh linux "$arch"
  native/build.sh linux "$arch" musl
  native/build.sh darwin "$arch"
  native/build.sh windows "$arch"
done
CGO_ENABLED=0 go test ./...
ci/verify.sh driver
ci/verify.sh cli
```

The verification scripts require Docker on Linux and a sibling tingly-box
checkout with its SDK submodules for CLI tests. The build script checks the
Go module checksum for mattn/go-sqlite3 v1.14.47 (SQLite 3.53.2), uses its
default SQLite features and disables extension loading. SQLite is public domain.
Timestamp layouts and scan type mapping are adapted from go-sqlite3 (see LICENSE).

Supported DSN options include _busy_timeout, _foreign_keys, _journal_mode
and _txlock. Use file: URIs for native SQLite URI options. Prepared queries
accept one statement. Exec accepts batches. Custom functions, hooks and
the complete mattn API are outside the CLI subset.

## License

puresqlite is licensed under the [MIT License](LICENSE).
See [third-party notices](THIRD_PARTY_NOTICES.md) for the embedded SQLite
libraries, adapted code and Go dependencies.
