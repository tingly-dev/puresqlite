package autodriver

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3" // GORM imports this even with cgo off.
)

func TestSelectedDriver(t *testing.T) {
	db, err := sql.Open(Name, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var version string
	if err := db.QueryRow("SELECT sqlite_version()").Scan(&version); err != nil || version == "" {
		t.Fatalf("%s: version %q, error %v", Name, version, err)
	}
}
