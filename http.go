package novarysearch

import "net/http"

// HeaderName is the HTTP field name defined by the No-Vary-Search extension.
const HeaderName = "No-Vary-Search"

// SetHeader sets the No-Vary-Search field on h to the canonical serialization
// of cfg. If cfg is the default config, the field is removed so that the
// conventional omitted form is used.
func SetHeader(h http.Header, cfg Config) {
	if h == nil {
		return
	}
	formatted := cfg.Format()
	if formatted == "" {
		h.Del(HeaderName)
		return
	}
	h.Set(HeaderName, formatted)
}

// Middleware returns net/http middleware that adds a No-Vary-Search response
// header for cfg.
//
// The header is written only when cfg is not the default config. The
// middleware wraps the ResponseWriter and applies the header immediately
// before the status or body is written, and only if a No-Vary-Search field is
// not already present. A downstream handler can therefore set a more specific
// No-Vary-Search value without being overwritten.
func Middleware(cfg Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rw := &nvsResponseWriter{ResponseWriter: w, cfg: cfg}
			next.ServeHTTP(rw, r)
			rw.applyHeader()
		})
	}
}

type nvsResponseWriter struct {
	http.ResponseWriter
	cfg         Config
	wroteHeader bool
}

func (w *nvsResponseWriter) WriteHeader(statusCode int) {
	w.applyHeader()
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *nvsResponseWriter) Write(p []byte) (int, error) {
	w.applyHeader()
	return w.ResponseWriter.Write(p)
}

func (w *nvsResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *nvsResponseWriter) Flush() {
	w.applyHeader()
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *nvsResponseWriter) applyHeader() {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	if w.cfg.IsDefault() {
		return
	}
	if w.Header().Get(HeaderName) != "" {
		return
	}
	SetHeader(w.Header(), w.cfg)
}
