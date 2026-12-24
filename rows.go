// Timestamp layouts and scan types adapted from go-sqlite3 v1.14.47.
// Copyright (C) 2019 Yasuhiro Matsumoto. See LICENSE.
package puresqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"reflect"
	"strings"
	"time"
	"unsafe"
)

var SQLiteTimestampFormats = []string{
	// By default, store timestamps with whatever timezone they come with.
	// When parsed, they will be returned with the same timezone.
	"2006-01-02 15:04:05.999999999-07:00",
	"2006-01-02T15:04:05.999999999-07:00",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02T15:04",
	"2006-01-02",
}

const (
	SQLITE_INTEGER = iota
	SQLITE_TEXT
	SQLITE_BLOB
	SQLITE_REAL
	SQLITE_NUMERIC
	SQLITE_TIME
	SQLITE_BOOL
	SQLITE_NULL
)

func scanType(cdt string) reflect.Type {
	t := strings.ToUpper(cdt)
	i := databaseTypeConvSqlite(t)
	switch i {
	case SQLITE_INTEGER:
		return reflect.TypeOf(sql.NullInt64{})
	case SQLITE_TEXT:
		return reflect.TypeOf(sql.NullString{})
	case SQLITE_BLOB:
		return reflect.TypeOf(sql.RawBytes{})
	case SQLITE_REAL:
		return reflect.TypeOf(sql.NullFloat64{})
	case SQLITE_NUMERIC:
		return reflect.TypeOf(sql.NullFloat64{})
	case SQLITE_BOOL:
		return reflect.TypeOf(sql.NullBool{})
	case SQLITE_TIME:
		return reflect.TypeOf(sql.NullTime{})
	}
	return reflect.TypeOf(new(any))
}

func databaseTypeConvSqlite(t string) int {
	if strings.Contains(t, "INT") {
		return SQLITE_INTEGER
	}
	if t == "CLOB" || t == "TEXT" ||
		strings.Contains(t, "CHAR") {
		return SQLITE_TEXT
	}
	if t == "BLOB" {
		return SQLITE_BLOB
	}
	if t == "REAL" || t == "FLOAT" ||
		strings.Contains(t, "DOUBLE") {
		return SQLITE_REAL
	}
	if t == "DATE" || t == "DATETIME" ||
		t == "TIMESTAMP" {
		return SQLITE_TIME
	}
	if t == "NUMERIC" ||
		strings.Contains(t, "DECIMAL") {
		return SQLITE_NUMERIC
	}
	if t == "BOOLEAN" {
		return SQLITE_BOOL
	}

	return SQLITE_NULL
}

type rows struct {
	s            *stmt
	ctx          context.Context
	names, types []string
}

func (r *rows) Columns() []string { return r.names }

func (r *rows) ColumnTypeDatabaseTypeName(i int) string { return r.types[i] }

func (r *rows) ColumnTypeNullable(int) (bool, bool) { return true, true }

func (r *rows) ColumnTypeScanType(i int) reflect.Type { return scanType(r.types[i]) }

func (r *rows) Close() error { return r.s.c.err(api.Reset(r.s.ptr)) }

func (r *rows) Next(dest []driver.Value) error {
	rc, err := r.s.step(r.ctx)
	if err != nil {
		return err
	}
	if rc == done {
		return io.EOF
	}
	p := r.s.ptr
	for j, decl := range r.types {
		i := int32(j)
		typ := databaseTypeConvSqlite(strings.ToUpper(decl))
		switch kind := api.Type(p, i); kind {
		case 1:
			n := api.Int(p, i)
			switch typ {
			case SQLITE_BOOL:
				dest[j] = n > 0
			case SQLITE_TIME:
				if n > 1e12 || n < -1e12 {
					dest[j] = time.UnixMilli(n).UTC()
				} else {
					dest[j] = time.Unix(n, 0).UTC()
				}
			default:
				dest[j] = n
			}
		case 2:
			dest[j] = api.Float(p, i)
		case 3, 4:
			data := unsafe.Slice(api.Blob(p, i), api.Bytes(p, i))
			if kind == 4 {
				dest[j] = append([]byte{}, data...)
				continue
			}
			v := string(data)
			if typ == SQLITE_TIME {
				var t time.Time
				for _, layout := range SQLiteTimestampFormats {
					if t, err = time.ParseInLocation(layout, strings.TrimSuffix(v, "Z"), time.UTC); err == nil {
						break
					}
				}
				dest[j] = t
			} else {
				dest[j] = v
			}
		default:
			dest[j] = nil
		}
	}
	return nil
}
