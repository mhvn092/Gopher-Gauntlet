// Package io_bufio_and_fs covers io.Reader/Writer composition (LimitReader, TeeReader),
// bufio.Scanner with custom SplitFuncs, and traversing virtual filesystems with io/fs.
package io_bufio_and_fs

import (
	"io"
	"io/fs"
)

// CountLinesAndCopy reads up to `maxBytes` from `r`, mirrors all read bytes into `mirror`,
// and counts non-empty trimmed lines using `bufio.Scanner`.
func CountLinesAndCopy(r io.Reader, mirror io.Writer, maxBytes int64) (int, error) {
	// TODO: combine io.LimitReader, io.TeeReader, and bufio.NewScanner
	return 0, nil
}

// ScanCSVTokens uses bufio.Scanner with a custom SplitFunc to split comma-separated
// tokens (trimming surrounding whitespace) without loading the whole input at once.
func ScanCSVTokens(r io.Reader) ([]string, error) {
	// TODO: implement custom bufio.SplitFunc splitting on ','
	return nil, nil
}

// FindGoFiles walks `fsys` via `fs.WalkDir` and returns sorted paths of all `.go` files.
func FindGoFiles(fsys fs.FS) ([]string, error) {
	// TODO: walk fsys with fs.WalkDir and collect sorted .go paths
	return nil, nil
}
