package puresqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// DriverName is distinct from the sqlite3 driver registered by mattn.
const DriverName = "puresqlite"

func init() { sql.Register(DriverName, &SQLiteDriver{}) }

type SQLiteDriver struct{}
type conn struct {
	db    uintptr
	begin string
}
type Error struct {
	Code, ExtendedCode int
	message            string
}

func (e Error) Error() string { return e.message }

func (c *conn) err(rc int32) error {
	if rc == 0 {
		return nil
	}
	if c.db == 0 {
		return fmt.Errorf("sqlite open failed (code %d)", rc)
	}
	return Error{int(rc), int(api.Extended(c.db)), api.Errmsg(c.db)}
}

func (*SQLiteDriver) Open(dsn string) (driver.Conn, error) {
	if strings.IndexByte(dsn, 0) >= 0 {
		return nil, errors.New("NUL in SQLite path")
	}
	path, query, _ := strings.Cut(dsn, "?")
	opts, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(path, "file:") {
		path = dsn
	}
	timeout := int64(5000)
	c := &conn{begin: "BEGIN"}
	var pragmas []string
	for key, values := range opts {
		v := strings.ToUpper(values[0])
		switch key {
		case "_busy_timeout", "_timeout":
			timeout, err = strconv.ParseInt(v, 10, 32)
			if err != nil || timeout < 0 {
				return nil, fmt.Errorf("invalid busy timeout %q", v)
			}
		case "_txlock":
			switch v {
			case "IMMEDIATE", "EXCLUSIVE", "DEFERRED":
				c.begin += " " + v
			default:
				return nil, fmt.Errorf("invalid transaction lock %q", v)
			}
		case "_journal_mode", "_journal":
			switch v {
			case "WAL", "DELETE", "TRUNCATE", "PERSIST", "MEMORY", "OFF":
				pragmas = append(pragmas, "PRAGMA journal_mode="+v)
				if v == "WAL" {
					pragmas = append(pragmas, "PRAGMA synchronous=NORMAL")
				}
			default:
				return nil, fmt.Errorf("invalid journal mode %q", v)
			}
		case "_foreign_keys", "_fk":
			switch v {
			case "1", "YES", "TRUE", "ON":
				pragmas = append(pragmas, "PRAGMA foreign_keys=ON")
			case "0", "NO", "FALSE", "OFF":
				pragmas = append(pragmas, "PRAGMA foreign_keys=OFF")
			default:
				return nil, fmt.Errorf("invalid foreign keys %q", v)
			}
		default:
			if strings.HasPrefix(key, "_") {
				return nil, fmt.Errorf("unsupported SQLite option %q", key)
			}
		}
	}
	if err = load(); err != nil {
		return nil, fmt.Errorf("load puresqlite: %w", err)
	}
	// READWRITE | CREATE | URI | FULLMUTEX
	rc := api.OpenV2(path, &c.db, 0x10046, 0)
	if err = c.err(rc); err == nil {
		err = c.err(api.Busy(c.db, int32(timeout)))
	}
	if err == nil {
		for _, q := range pragmas {
			if _, err = c.ExecContext(context.Background(), q, nil); err != nil {
				break
			}
		}
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func (c *conn) Close() error {
	if c.db == 0 {
		return nil
	}
	err := c.err(api.Close(c.db))
	c.db = 0
	return err
}

type tx struct{ c *conn }

func (c *conn) Begin() (driver.Tx, error) { return c.BeginTx(context.Background(), driver.TxOptions{}) }

func (c *conn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	if _, err := c.ExecContext(ctx, c.begin, nil); err != nil {
		return nil, err
	}
	return tx{c}, nil
}

func (t tx) Commit() error {
	_, err := t.c.ExecContext(context.Background(), "COMMIT", nil)
	if err != nil {
		t.Rollback()
	}
	return err
}

func (t tx) Rollback() error {
	_, err := t.c.ExecContext(context.Background(), "ROLLBACK", nil)
	return err
}

type result struct{ id, changes int64 }

func (r result) LastInsertId() (int64, error) { return r.id, nil }

func (r result) RowsAffected() (int64, error) { return r.changes, nil }

// Compile the next statement only after the previous one executed (DDL batches).
func (c *conn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	var res driver.Result = result{}
	for q != "" {
		s, tail, err := c.prepare(q)
		if err != nil {
			return nil, err
		}
		q = tail
		if s == nil {
			continue
		}
		n := s.NumInput()
		if len(args) < n || (strings.TrimSpace(tail) == "" && len(args) != n) {
			s.Close()
			return nil, errors.New("SQLite argument count mismatch")
		}
		res, err = s.ExecContext(ctx, args[:n])
		s.Close()
		if err != nil {
			return nil, err
		}
		args = args[n:]
	}
	if len(args) != 0 {
		return nil, errors.New("unused SQLite arguments")
	}
	return res, nil
}
