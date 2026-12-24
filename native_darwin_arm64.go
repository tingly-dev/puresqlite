package puresqlite

import _ "embed"

//go:embed native/sqlite_darwin_arm64.dylib
var library []byte
