package io_bufio_and_fs

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCountLinesAndScanCSV(t *testing.T) {
	var mirror bytes.Buffer
	n, err := CountLinesAndCopy(strings.NewReader("alpha\n\nbeta\ngamma"), &mirror, 12)
	if err != nil {
		t.Fatalf("CountLinesAndCopy error: %v", err)
	}
	// First 12 bytes: "alpha\n\nbeta\n" -> 2 non-empty lines
	if n != 2 || mirror.String() != "alpha\n\nbeta\n" {
		t.Fatalf("got n=%d mirror=%q", n, mirror.String())
	}

	toks, err := ScanCSVTokens(strings.NewReader(" go , rust , , zig "))
	if err != nil {
		t.Fatalf("ScanCSVTokens error: %v", err)
	}
	if !slices.Equal(toks, []string{"go", "rust", "zig"}) {
		t.Fatalf("toks = %v", toks)
	}
}

func TestFindGoFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"main.go":        {Data: []byte("package main")},
		"README.md":      {Data: []byte("hi")},
		"pkg/a.go":       {Data: []byte("package pkg")},
		"pkg/sub/b.go":   {Data: []byte("package sub")},
		"pkg/sub/c.txt":  {Data: []byte("ignore")},
	}
	got, err := FindGoFiles(fsys)
	if err != nil {
		t.Fatalf("FindGoFiles error: %v", err)
	}
	want := []string{"main.go", "pkg/a.go", "pkg/sub/b.go"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
