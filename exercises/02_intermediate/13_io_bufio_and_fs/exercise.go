// Package io_bufio_and_fs covers io.Reader/Writer composition (LimitReader, TeeReader),
// bufio.Scanner with custom SplitFuncs, and traversing virtual filesystems with io/fs.
package io_bufio_and_fs

import (
	"bufio"
	"bytes"
	"io"
	"io/fs"
	"slices"
	"strings"
)

// CountLinesAndCopy reads up to `maxBytes` from `r`, mirrors all read bytes into `mirror`,
// and counts non-empty trimmed lines using `bufio.Scanner`.
func CountLinesAndCopy(r io.Reader, mirror io.Writer, maxBytes int64) (int, error) {
	limited := io.LimitReader(r, maxBytes)
	teed := io.TeeReader(limited, mirror)
	sc := bufio.NewScanner(teed)
	count := 0
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) != "" {
			count++
		}
	}
	return count, sc.Err()
}

// ScanCSVTokens uses bufio.Scanner with a custom SplitFunc to split comma-separated
// tokens (trimming surrounding whitespace) without loading the whole input at once.
func ScanCSVTokens(r io.Reader) ([]string, error) {
	sc := bufio.NewScanner(r)
	sc.Split(func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		if atEOF && len(data) == 0 {
			return 0, nil, nil
		}
		if i := bytes.IndexByte(data, ','); i >= 0 {
			return i + 1, bytes.TrimSpace(data[:i]), nil
		}
		if atEOF {
			return len(data), bytes.TrimSpace(data), nil
		}
		return 0, nil, nil
	})
	var out []string
	for sc.Scan() {
		if tok := sc.Text(); tok != "" {
			out = append(out, tok)
		}
	}
	return out, sc.Err()
}

// FindGoFiles walks `fsys` via `fs.WalkDir` and returns sorted paths of all `.go` files.
func FindGoFiles(fsys fs.FS) ([]string, error) {
	var paths []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".go") {
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(paths)
	return paths, nil
}
