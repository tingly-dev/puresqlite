//go:build !musl

package puresqlite

import _ "embed"

//go:embed native/sqlite_linux_arm64.so
var library []byte
