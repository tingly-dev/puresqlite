package puresqlite

import _ "embed"

//go:embed native/sqlite_windows_amd64.dll
var library []byte
