package puresqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/tingly-dev/puresqlite"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open(puresqlite.DriverName, filepath.Join(t.TempDir(), "probe.db")+"?_busy_timeout=100&_journal_mode=WAL&_foreign_keys=1&_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestBindings(t *testing.T) {
	db := openDB(t)
	now := time.Now().UTC()
	res, err := db.Exec("create table sample(s text,b blob,n integer,r real,ok boolean,dt datetime,z blob); insert into sample values(?,?,?,?,?,?,?)", "a\x00b", []byte{}, int64(1)<<50, 2.25, true, now, []byte(nil))
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Fatal(n)
	}
	if id, _ := res.LastInsertId(); id != 1 {
		t.Fatal(id)
	}
	stmt, err := db.Prepare("select * from sample where n=:n")
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()
	for range 2 {
		var s string
		var b, z []byte
		var n int64
		var r float64
		var ok bool
		var dt time.Time
		err = stmt.QueryRow(sql.Named("n", int64(1)<<50)).Scan(&s, &b, &n, &r, &ok, &dt, &z)
		if err != nil {
			t.Fatal(err)
		}
		if s != "a\x00b" || b == nil || len(b) != 0 || n != 1<<50 || r != 2.25 || !ok || dt != now || z != nil {
			t.Fatalf("%q %#v %d %f %v %v %#v", s, b, n, r, ok, dt, z)
		}
	}
}

func TestConnections(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	for range 2 {
		c, err := db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		for k, want := range map[string]string{"busy_timeout": "100", "foreign_keys": "1", "journal_mode": "wal", "synchronous": "1"} {
			var got string
			if err = c.QueryRowContext(ctx, "pragma "+k).Scan(&got); err != nil || got != want {
				t.Fatalf("%s=%q %v", k, got, err)
			}
		}
	}
	a, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Rollback()
	if b, err := db.Begin(); err == nil {
		b.Rollback()
		t.Fatal("second immediate writer acquired lock")
	}
}

func TestInterrupt(t *testing.T) {
	db := openDB(t)
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	var n int
	err := db.QueryRowContext(ctx, "with recursive seq(i) as (values(0) union all select i+1 from seq where i<100000000) select sum(i) from seq").Scan(&n)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if err = db.QueryRow("select 1").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func TestRollbackAndErrors(t *testing.T) {
	db := openDB(t)
	if _, err := db.Exec("create table sample(id integer primary key); insert into sample values(1)"); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec("insert into sample values(2)"); err != nil {
		t.Fatal(err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("insert into sample values(1)"); err == nil {
		t.Fatal("missing constraint error")
	}
	if _, err = db.Exec("insert into sample values(?)", 2, 3); err == nil {
		t.Fatal("unused argument")
	}
	var count int
	if err = db.QueryRow("select count(*) from sample").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
