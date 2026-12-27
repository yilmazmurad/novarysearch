// Package novarysearch implements the IETF HTTPBIS No-Vary-Search HTTP caching
// extension (draft-ietf-httpbis-no-vary-search).
//
// The No-Vary-Search response header lets an origin declare that some query
// parameters, or the order of those parameters, do not affect the resource
// identified by a URL. Caches, CDNs, and browsers (including Speculation Rules
// prefetch and prerender) can then reuse a stored response for URLs that differ
// only in those ignored parts of the query.
//
// This package is stdlib-only. It includes a focused RFC 9651 Structured Field
// Dictionary parser and serializer sufficient for No-Vary-Search, WHATWG
// application/x-www-form-urlencoded query parsing, and the specification's
// "equivalent modulo variation config" comparison.
//
// Typical use:
//
//	cfg, err := novarysearch.Parse(`params=("utm_source" "utm_medium")`)
//	if err != nil {
//	    cfg = novarysearch.Default()
//	}
//	if cfg.Equivalent(cachedURL, requestURL) {
//	    // reuse the cached response
//	}
package novarysearch
