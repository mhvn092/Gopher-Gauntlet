// Package http_io_and_goroutine_leaks covers:
//  1. `io.Reader.Read` returning `n > 0` AND `err == io.EOF` on the same call.
//  2. Draining `resp.Body` before `resp.Body.Close()` for HTTP keep-alive reuse + client timeouts.
package http_io_and_goroutine_leaks

import (
	"context"
	"io"
	"net/http"
)

// ReadAllChunked reads from `r` in 3-byte chunks and returns all bytes.
// Must process `buf[:n]` whenever `n > 0` BEFORE checking `err == io.EOF`!
func ReadAllChunked(r io.Reader) ([]byte, error) {
	// TODO: loop reading into a 3-byte buffer, handling n > 0 before err
	return nil, nil
}

// FetchBody performs a context-bound GET request (using a timeout-configured client
// if client == nil), reads the body, and drains + closes resp.Body for keep-alive reuse.
func FetchBody(ctx context.Context, client *http.Client, url string) ([]byte, int, error) {
	// TODO: http.NewRequestWithContext, client.Do, io.Copy(io.Discard, resp.Body) + Close()
	return nil, 0, nil
}
