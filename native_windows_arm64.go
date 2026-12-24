package puresqlite

import _ "embed"

//go:embed native/sqlite_windows_arm64.dll
var library []byte
