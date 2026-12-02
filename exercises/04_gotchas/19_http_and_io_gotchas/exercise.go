// Package http_and_io_gotchas covers two essential standard-library traps:
//  1. `io.Reader.Read(p)` is ALLOWED to return `n > 0` AND `err == io.EOF` on the SAME call!
//     If you check `if err != nil { return ... }` before processing `p[:n]`, you drop the final bytes!
//  2. `http.DefaultClient` has NO timeout (hangs forever), and failing to drain `resp.Body`
//     before `resp.Body.Close()` prevents HTTP/1.1 keep-alive connection reuse!
package http_and_io_gotchas

import (
	"context"
	"io"
	"net/http"
	"time"
)

// ReadAllChunked reads from `r` in tiny 3-byte chunks and returns all bytes read.
// CRITICAL: handle `n > 0` BEFORE checking `err` so a reader returning (n>0, io.EOF)
// on the final read does NOT lose its trailing bytes!
func ReadAllChunked(r io.Reader) ([]byte, error) {
	var out []byte
	buf := make([]byte, 3)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			out = append(out, buf[:n]...)
		}
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// FetchBody performs a GET request to `url` using `client` (or a timeout-configured
// client if nil), binds `ctx` to the request, reads the full body, and drains/closes
// resp.Body cleanly so underlying TCP keep-alive connections can be reused!
func FetchBody(ctx context.Context, client *http.Client, url string) ([]byte, int, error) {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}
