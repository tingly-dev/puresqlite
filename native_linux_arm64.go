//go:build !musl

package sqlite3

import _ "embed"

//go:embed native/sqlite_linux_arm64.so
var library []byte
