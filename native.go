// Package puresqlite provides a database/sql-compatible subset of go-sqlite3.
package puresqlite

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"

	"github.com/ebitengine/purego"
)

// Handles are SQLite-owned pointers. All calls use the C ABI (int is 32 bits).
var api struct {
	OpenV2    func(string, *uintptr, int32, uintptr) int32        `symbol:"sqlite3_open_v2"`
	Close     func(uintptr) int32                                 `symbol:"sqlite3_close_v2"`
	Errmsg    func(uintptr) string                                `symbol:"sqlite3_errmsg"`
	Extended  func(uintptr) int32                                 `symbol:"sqlite3_extended_errcode"`
	Busy      func(uintptr, int32) int32                          `symbol:"sqlite3_busy_timeout"`
	Interrupt func(uintptr)                                       `symbol:"sqlite3_interrupt"`
	Prepare   func(uintptr, *byte, int32, *uintptr, **byte) int32 `symbol:"sqlite3_prepare_v2"`
	Step      func(uintptr) int32                                 `symbol:"sqlite3_step"`
	Reset     func(uintptr) int32                                 `symbol:"sqlite3_reset"`
	Clear     func(uintptr) int32                                 `symbol:"sqlite3_clear_bindings"`
	Finalize  func(uintptr) int32                                 `symbol:"sqlite3_finalize"`
	Count     func(uintptr) int32                                 `symbol:"sqlite3_bind_parameter_count"`
	Parameter func(uintptr, int32) string                         `symbol:"sqlite3_bind_parameter_name"`
	BindInt   func(uintptr, int32, int64) int32                   `symbol:"sqlite3_bind_int64"`
	BindFloat func(uintptr, int32, float64) int32                 `symbol:"sqlite3_bind_double"`
	BindNull  func(uintptr, int32) int32                          `symbol:"sqlite3_bind_null"`
	BindText  func(uintptr, int32, *byte, int32, uintptr) int32   `symbol:"sqlite3_bind_text"`
	BindBlob  func(uintptr, int32, *byte, int32, uintptr) int32   `symbol:"sqlite3_bind_blob"`
	Columns   func(uintptr) int32                                 `symbol:"sqlite3_column_count"`
	Name      func(uintptr, int32) string                         `symbol:"sqlite3_column_name"`
	Decl      func(uintptr, int32) string                         `symbol:"sqlite3_column_decltype"`
	Type      func(uintptr, int32) int32                          `symbol:"sqlite3_column_type"`
	Int       func(uintptr, int32) int64                          `symbol:"sqlite3_column_int64"`
	Float     func(uintptr, int32) float64                        `symbol:"sqlite3_column_double"`
	Blob      func(uintptr, int32) *byte                          `symbol:"sqlite3_column_blob"`
	Bytes     func(uintptr, int32) int32                          `symbol:"sqlite3_column_bytes"`
	LastID    func(uintptr) int64                                 `symbol:"sqlite3_last_insert_rowid"`
	Changes   func(uintptr) int64                                 `symbol:"sqlite3_changes64"`
}

// Publish complete files atomically, even when several CLI processes start together.
func extract() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "puresqlite")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	hash := sha256.Sum256(library)
	path := filepath.Join(dir, fmt.Sprintf("%x"+libraryExt, hash))
	if data, e := os.ReadFile(path); e == nil && sha256.Sum256(data) == hash {
		return path, nil
	}
	f, err := os.CreateTemp(dir, ".sqlite-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(library)
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err := os.Rename(f.Name(), path); err != nil {
		// Windows may already have mapped a concurrent writer's DLL.
		if data, e := os.ReadFile(path); e != nil || sha256.Sum256(data) != hash {
			return "", err
		}
	}
	return path, nil
}

// SQLite remains loaded for the process lifetime.
var load = sync.OnceValue(func() error {
	path, err := extract()
	if err != nil {
		// Windows cannot unlink a loaded DLL. Unix keeps an
		// unlinked shared object mapped until the process exits.
		if libraryExt == ".dll" {
			return err
		}
		dir, tempErr := os.MkdirTemp("", "puresqlite-*")
		if tempErr != nil {
			return fmt.Errorf("cache: %v, temporary directory: %w", err, tempErr)
		}
		defer os.RemoveAll(dir)
		path = filepath.Join(dir, "sqlite"+libraryExt)
		if e := os.WriteFile(path, library, 0600); e != nil {
			return e
		}
	}
	lib, err := openLibrary(path)
	if err != nil {
		return err
	}
	v := reflect.ValueOf(&api).Elem()
	for i := 0; i < v.NumField(); i++ {
		symbol := v.Type().Field(i).Tag.Get("symbol")
		ptr, err := lookupSymbol(lib, symbol)
		if err != nil {
			return err
		}
		purego.RegisterFunc(v.Field(i).Addr().Interface(), ptr)
	}
	return nil
})
