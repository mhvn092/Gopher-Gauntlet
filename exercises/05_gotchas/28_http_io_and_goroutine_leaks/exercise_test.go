package http_io_and_goroutine_leaks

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

type eofWithData struct {
	chunks [][]byte
	idx    int
}

func (r *eofWithData) Read(p []byte) (int, error) {
	if r.idx >= len(r.chunks) {
		return 0, io.EOF
	}
	n := copy(p, r.chunks[r.idx])
	r.idx++
	if r.idx == len(r.chunks) {
		return n, io.EOF
	}
	return n, nil
}

func TestReadAllChunkedAndFetchBody(t *testing.T) {
	got, err := ReadAllChunked(&eofWithData{chunks: [][]byte{[]byte("hel"), []byte("lo")}})
	if err != nil || string(got) != "hello" {
		t.Fatalf("ReadAllChunked = (%q, %v)", got, err)
	}

	var conns atomic.Int32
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
	srv.Config.ConnState = func(_ net.Conn, st http.ConnState) {
		if st == http.StateNew {
			conns.Add(1)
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
	if conns.Load() != 1 {
		t.Fatalf("expected 1 reused connection, got %d", conns.Load())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, _, err := FetchBody(ctx, client, srv.URL+"/slow"); err == nil {
		t.Fatalf("expected timeout error")
	}
}
