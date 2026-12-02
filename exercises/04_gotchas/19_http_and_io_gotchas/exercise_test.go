package http_and_io_gotchas

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// eofWithDataReader returns data AND io.EOF on the very same Read call.
type eofWithDataReader struct {
	chunks [][]byte
	idx    int
}

func (r *eofWithDataReader) Read(p []byte) (int, error) {
	if r.idx >= len(r.chunks) {
		return 0, io.EOF
	}
	n := copy(p, r.chunks[r.idx])
	r.idx++
	if r.idx == len(r.chunks) {
		return n, io.EOF // Legal io.Reader contract: n > 0 AND io.EOF!
	}
	return n, nil
}

func TestReadAllChunkedHandlesDataWithEOF(t *testing.T) {
	r := &eofWithDataReader{
		chunks: [][]byte{[]byte("hel"), []byte("lo!"), []byte("go")},
	}
	got, err := ReadAllChunked(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "hello!go" {
		t.Fatalf("got %q, want %q (dropped trailing bytes returned alongside io.EOF!)", got, "hello!go")
	}
}

func TestFetchBodyReusesConnectionAndRespectsContext(t *testing.T) {
	var newConns atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			select {
			case <-r.Context().Done():
			case <-time.After(300 * time.Millisecond):
			}
			return
		}
		_, _ = w.Write([]byte("pong"))
	}))
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConns.Add(1)
		}
	}
	srv.Start()
	defer srv.Close()

	client := srv.Client()
	for range 5 {
		body, code, err := FetchBody(context.Background(), client, srv.URL+"/ping")
		if err != nil || code != 200 || string(body) != "pong" {
			t.Fatalf("FetchBody = (%q, %d, %v)", body, code, err)
		}
	}
	if newConns.Load() != 1 {
		t.Fatalf("expected 1 reused TCP connection across 5 requests, got %d (did you drain & close resp.Body?)", newConns.Load())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, _, err := FetchBody(ctx, client, srv.URL+"/slow"); err == nil {
		t.Fatalf("expected context timeout error on /slow")
	}
}
