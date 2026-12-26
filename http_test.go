package novarysearch

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetHeader(t *testing.T) {
	t.Parallel()

	h := make(http.Header)
	cfg, err := Parse(`params=("utm_source")`)
	if err != nil {
		t.Fatal(err)
	}
	SetHeader(h, cfg)
	if got := h.Get(HeaderName); got != `params=("utm_source")` {
		t.Fatalf("header = %q", got)
	}
	SetHeader(h, Default())
	if got := h.Get(HeaderName); got != "" {
		t.Fatalf("default should remove header, got %q", got)
	}
	SetHeader(nil, cfg)
}

func TestMiddlewareSetsHeader(t *testing.T) {
	t.Parallel()

	cfg, err := Parse("key-order")
	if err != nil {
		t.Fatal(err)
	}
	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.com/", nil))
	if got := rec.Header().Get(HeaderName); got != "key-order" {
		t.Fatalf("header = %q, want key-order", got)
	}
}

func TestMiddlewareDoesNotClobber(t *testing.T) {
	t.Parallel()

	cfg, err := Parse("key-order")
	if err != nil {
		t.Fatal(err)
	}
	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(HeaderName, `except=("id")`)
		_, _ = w.Write([]byte("ok"))
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.com/", nil))
	if got := rec.Header().Get(HeaderName); got != `except=("id")` {
		t.Fatalf("header = %q, want downstream value", got)
	}
}

func TestMiddlewareDefaultOmitsHeader(t *testing.T) {
	t.Parallel()

	handler := Middleware(Default())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := rec.Header().Get(HeaderName); got != "" {
		t.Fatalf("default middleware wrote %q", got)
	}
}

func TestMiddlewareAppliesWhenHandlerWritesNothing(t *testing.T) {
	t.Parallel()

	cfg, err := Parse(`params=("q")`)
	if err != nil {
		t.Fatal(err)
	}
	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := rec.Header().Get(HeaderName); got != `params=("q")` {
		t.Fatalf("header = %q", got)
	}
}
