[English](README.md) | [Türkçe](README.tr.md)

# novarysearch

Zero-dependency Go library for the IETF HTTPBIS [`No-Vary-Search`](https://httpwg.org/http-extensions/draft-ietf-httpbis-no-vary-search.html) HTTP caching extension (`draft-ietf-httpbis-no-vary-search`).

Modern browsers (Chrome, Edge, Speculation Rules prefetch/prerender) and HTTP caches/CDNs use `No-Vary-Search` to ignore tracking or otherwise irrelevant query parameters, or parameter order, when matching cached responses. This package implements that specification with the Go standard library only.

## Features

- RFC 9651 Structured Field Dictionary parse and canonical serialization for `No-Vary-Search`
- Spec data model: `NoVaryParams`, `VaryParams`, `VaryOnKeyOrder`
- `Parse` / `Obtain` (including multi-line header combination)
- WHATWG `application/x-www-form-urlencoded` query parsing
- URL equivalence modulo a variation config, including UTF-16 code-unit key ordering
- Canonical `CacheKey` values that agree with `Equivalent`
- `net/http` helpers: `SetHeader` and response middleware

## Installation

```bash
go get github.com/yilmazmurad/novarysearch
```

Requires Go 1.23 or later.

## Usage

### Parse a header

```go
cfg, err := novarysearch.Parse(`params=("utm_source" "utm_medium")`)
if err != nil {
    cfg = novarysearch.Default()
}

cfg = novarysearch.Obtain(resp.Header)
```

`Parse` returns `(Default(), err)` on invalid syntax or invalid member types. `Obtain` combines repeated `No-Vary-Search` field lines and returns `Default()` when the field is absent or invalid.

### Compare URLs

```go
cfg, _ := novarysearch.Parse(`key-order, params=("utm_source")`)

same, err := cfg.EquivalentStrings(
    "https://example.com/search?q=go&utm_source=ad",
    "https://example.com/search?utm_source=news&q=go",
)
```

With a non-default config, queries are parsed as `application/x-www-form-urlencoded`. With the default config, raw query strings are compared literally, so `/a` and `/a?` stay distinct.

### Cache keys

```go
key := cfg.CacheKey(requestURL)
// cfg.Equivalent(a, b) == (cfg.CacheKey(a) == cfg.CacheKey(b))
```

### net/http middleware

```go
cfg, _ := novarysearch.Parse(`params=("utm_source" "utm_medium")`)

mux := http.NewServeMux()
mux.HandleFunc("/", handler)

http.ListenAndServe(":8080", novarysearch.Middleware(cfg)(mux))
```

`Middleware` writes `No-Vary-Search` only when `cfg` is not the default. It applies the header immediately before the response is written, and only if the field is not already set, so a downstream handler can supply a more specific value without being overwritten.

`SetHeader` writes the canonical field value, or removes the field when `cfg` is the default.

## Specification notes

This library follows the December 2026 IETF HTTPBIS draft:

- `key-order` must be a Structured Field boolean. Bare `key-order` and `key-order=?1` mean “do not vary on key order”.
- `params` and `except` must be inner lists of strings. Booleans such as `params=?1` are invalid.
- `params` and `except` cannot both be present.
- Unknown dictionary keys and item/inner-list parameters are ignored.
- Each `params` / `except` string is decoded with the spec “parse a key” algorithm: `+` becomes space, then WHATWG percent-decode, then UTF-8 decode without BOM.
- Query comparison does not apply Unicode NFC/NFD normalization. Malformed `%` escapes stay literal. Invalid UTF-8 becomes U+FFFD.
- When key order is ignored, pairs are stably sorted with WHATWG Infra UTF-16 code-unit order.

`Default().Format()` returns the empty string, matching the conventional omission of the header.

## Tests

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## License

MIT. See [LICENSE](LICENSE).
