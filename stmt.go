package puresqlite

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

type stmt struct {
	c   *conn
	ptr uintptr
}

func (c *conn) prepare(q string) (*stmt, string, error) {
	if len(q) >= math.MaxInt32 || strings.IndexByte(q, 0) >= 0 {
		return nil, "", errors.New("invalid SQLite statement")
	}
	data := append([]byte(q), 0)
	var tail *byte
	s := &stmt{c: c}
	rc := api.Prepare(c.db, &data[0], int32(len(data)), &s.ptr, &tail)
	if rc != 0 {
		return nil, "", c.err(rc)
	}
	offset := uintptr(unsafe.Pointer(tail)) - uintptr(unsafe.Pointer(&data[0]))
	runtime.KeepAlive(data)
	if s.ptr == 0 {
		s = nil
	}
	return s, q[offset:], nil
}

func (c *conn) Prepare(q string) (driver.Stmt, error) {
	s, tail, err := c.prepare(q)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, errors.New("empty SQLite statement")
	}
	if strings.TrimSpace(tail) != "" {
		s.Close()
		return nil, errors.New("expected a single prepared SQLite statement")
	}
	return s, nil
}

func (s *stmt) Close() error {
	rc := api.Finalize(s.ptr)
	s.ptr = 0
	return s.c.err(rc)
}

func (s *stmt) NumInput() int { return int(api.Count(s.ptr)) }

func (s *stmt) bind(args []driver.NamedValue) error {
	api.Reset(s.ptr)
	api.Clear(s.ptr)
	if len(args) != s.NumInput() {
		return errors.New("SQLite argument count mismatch")
	}
	for i, a := range args {
		idx := int32(i + 1)
		if name := api.Parameter(s.ptr, idx); len(name) > 1 && name[0] != '?' {
			for _, arg := range args {
				if arg.Name == name[1:] {
					a = arg
					break
				}
			}
		}
		var rc int32
		switch v := a.Value.(type) {
		case nil:
			rc = api.BindNull(s.ptr, idx)
		case bool:
			var n int64
			if v {
				n = 1
			}
			rc = api.BindInt(s.ptr, idx, n)
		case int64:
			rc = api.BindInt(s.ptr, idx, v)
		case float64:
			rc = api.BindFloat(s.ptr, idx, v)
		case time.Time:
			rc = s.bytes(idx, []byte(v.Format(SQLiteTimestampFormats[0])), false)
		case string:
			rc = s.bytes(idx, []byte(v), false)
		case []byte:
			if v == nil {
				rc = api.BindNull(s.ptr, idx)
			} else {
				rc = s.bytes(idx, v, true)
			}
		default:
			return fmt.Errorf("unsupported SQLite value %T", v)
		}
		if rc != 0 {
			return s.c.err(rc)
		}
	}
	return nil
}

func (s *stmt) bytes(i int32, v []byte, blob bool) int32 {
	if len(v) > math.MaxInt32 {
		return 18
	} // SQLITE_TOOBIG
	n := int32(len(v))
	if n == 0 {
		v = []byte{0}
	} // A NULL pointer denotes SQL NULL, even at length zero.
	bind := api.BindText
	if blob {
		bind = api.BindBlob
	}
	return bind(s.ptr, i, &v[0], n, ^uintptr(0)) // SQLITE_TRANSIENT copies before return
}

const (
	row  = 100
	done = 101
)

func (s *stmt) step(ctx context.Context) (int32, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	// Wait for an in-flight interrupt before returning this connection to the pool.
	if ctx.Done() != nil {
		finished := make(chan struct{})
		stop := context.AfterFunc(ctx, func() { api.Interrupt(s.c.db); close(finished) })
		defer func() {
			if !stop() {
				<-finished
			}
		}()
	}
	rc := api.Step(s.ptr)
	if rc == row || rc == done {
		return rc, nil
	}
	if err := ctx.Err(); err != nil {
		return rc, err
	}
	return rc, s.c.err(rc)
}

func named(values []driver.Value) []driver.NamedValue {
	args := make([]driver.NamedValue, len(values))
	for i, v := range values {
		args[i] = driver.NamedValue{Ordinal: i + 1, Value: v}
	}
	return args
}

func (s *stmt) Exec(v []driver.Value) (driver.Result, error) {
	return s.ExecContext(context.Background(), named(v))
}

func (s *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if err := s.bind(args); err != nil {
		return nil, err
	}
	defer api.Reset(s.ptr)
	for {
		rc, err := s.step(ctx)
		if err != nil {
			return nil, err
		}
		if rc == done {
			return result{api.LastID(s.c.db), api.Changes(s.c.db)}, nil
		}
	}
}

func (s *stmt) Query(v []driver.Value) (driver.Rows, error) {
	return s.QueryContext(context.Background(), named(v))
}

func (s *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if err := s.bind(args); err != nil {
		return nil, err
	}
	r := &rows{s: s, ctx: ctx}
	for i, n := int32(0), api.Columns(s.ptr); i < n; i++ {
		r.names = append(r.names, api.Name(s.ptr, i))
		r.types = append(r.types, api.Decl(s.ptr, i))
	}
	return r, nil
}
