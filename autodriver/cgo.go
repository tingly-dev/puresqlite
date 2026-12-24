//go:build cgo

// Package autodriver selects a database/sql driver using the Go cgo build tag.
package autodriver

import _ "github.com/mattn/go-sqlite3"

const Name = "sqlite3"
