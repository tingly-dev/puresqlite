package puresqlite

import _ "embed"

//go:embed native/sqlite_darwin_amd64.dylib
var library []byte
