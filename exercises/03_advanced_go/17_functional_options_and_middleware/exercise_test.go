package functional_options_and_middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestFunctionalOptions(t *testing.T) {
	cfg, err := NewServerConfig(WithAddr(":9090"), WithTimeout(2*time.Second))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Addr != ":9090" || cfg.Timeout != 2*time.Second || cfg.MaxBody != 1<<20 {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if _, err := NewServerConfig(WithTimeout(-1)); err == nil {
		t.Fatalf("expected error for negative timeout")
	}
}

func TestContextKeyIsolationAndMiddlewareChain(t *testing.T) {
	// Collision-proof against string key "request_id"
	ctx := context.WithValue(context.Background(), "request_id", "wrong")
	if _, ok := RequestIDFromContext(ctx); ok {
		t.Fatalf("collided with plain string key!")
	}
	ctx = WithRequestID(ctx, "req-42")
	if id, ok := RequestIDFromContext(ctx); !ok || id != "req-42" {
		t.Fatalf("RequestIDFromContext got (%q, %v)", id, ok)
	}

	var trace []string
	mw := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				trace = append(trace, name+":in")
				next.ServeHTTP(w, r)
				trace = append(trace, name+":out")
			})
		}
	}
	h := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trace = append(trace, "handler")
	}), mw("first"), mw("second"))

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	want := []string{"first:in", "second:in", "handler", "second:out", "first:out"}
	if !slices.Equal(trace, want) {
		t.Fatalf("trace = %v, want %v", trace, want)
	}
}
