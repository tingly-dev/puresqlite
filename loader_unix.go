//go:build linux || darwin

package puresqlite

import (
	"runtime"

	"github.com/ebitengine/purego"
)

var libraryExt = map[string]string{"linux": ".so", "darwin": ".dylib"}[runtime.GOOS]

func openLibrary(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
}

func lookupSymbol(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}
