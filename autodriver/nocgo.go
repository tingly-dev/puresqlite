//go:build !cgo

// Package autodriver selects a database/sql driver using the Go cgo build tag.
package autodriver

import "github.com/tingly-dev/puresqlite"

const Name = puresqlite.DriverName
