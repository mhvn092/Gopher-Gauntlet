// Package http_io_and_goroutine_leaks covers:
//  1. `io.Reader.Read` returning `n > 0` AND `err == io.EOF` on the same call.
//  2. Draining `resp.Body` before `resp.Body.Close()` for HTTP keep-alive reuse + client timeouts.
package http_io_and_goroutine_leaks

import (
	"context"
	"io"
	"net/http"
	"time"
)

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
