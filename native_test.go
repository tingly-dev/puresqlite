package sqlite3

import (
	"bytes"
	"os"
	"testing"
)

func TestCacheRepair(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	path, err := extract()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("incomplete"), 0600); err != nil {
		t.Fatal(err)
	}
	again, err := extract()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(again)
	if err != nil || path != again || !bytes.Equal(data, library) {
		t.Fatalf("failed to repair %s: %v", path, err)
	}
}
