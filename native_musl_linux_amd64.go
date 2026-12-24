//go:build musl

package puresqlite

import _ "embed"

//go:embed native/sqlite_linux_amd64_musl.so
var library []byte
