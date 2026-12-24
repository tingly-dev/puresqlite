# Third-party notices

The [MIT License](LICENSE) covers Tingly's contributions to puresqlite.
The following components retain their original terms.

## go-sqlite3

[github.com/mattn/go-sqlite3 v1.14.47](https://github.com/mattn/go-sqlite3/tree/v1.14.47)
is the driver selected by `autodriver` in cgo builds. The puresqlite driver
also adapts its timestamp layouts and scan type mapping. The project's
[LICENSE](LICENSE) includes Yasuhiro Matsumoto's original copyright notice
and the full MIT permission and warranty terms.

## SQLite

The shared libraries in [native](native/) are built from the SQLite 3.53.2
amalgamation (`sqlite3-binding.c`) distributed with go-sqlite3 v1.14.47.
The SQLite authors have dedicated the SQLite source code to the
[public domain](https://sqlite.org/copyright.html).

## purego

[github.com/ebitengine/purego v0.9.1](https://github.com/ebitengine/purego/tree/v0.9.1)
lets the puresqlite driver call the native SQLite library without cgo.
The Ebitengine Authors license purego under the
[Apache License, Version 2.0](licenses/purego.txt).

## Go

Go binaries include the Go runtime and standard library. Parts of purego's
`internal/fakecgo` package also derive from the Go runtime. The Go Authors'
[BSD 3-Clause license](licenses/Go.txt) applies to that code.

When redistributing a binary, include the license texts and notices for
the components it contains. Preserve the MIT notice for copies or
substantial portions of puresqlite, including the adapted go-sqlite3 code.
