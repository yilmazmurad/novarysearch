package novarysearch

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// Equivalent reports whether a and b are equivalent modulo this variation
// config, following the specification algorithm.
//
// Scheme and host are compared case-insensitively. Default ports are treated
// as equivalent to an omitted port. Paths must match. When the config is the
// default, raw query strings are compared literally, so "/a" and "/a?" differ.
// Otherwise queries are parsed with the WHATWG
// application/x-www-form-urlencoded parser, filtered, optionally stably sorted
// by UTF-16 code-unit order, and compared pair by pair.
func (c Config) Equivalent(a, b *url.URL) bool {
	if a == nil || b == nil {
		return a == b
	}
	if !sameOriginPath(a, b) {
		return false
	}
	cfg := c.normalized()
	if cfg.IsDefault() {
		return rawQuery(a) == rawQuery(b) && queryPresent(a) == queryPresent(b)
	}

	pairsA := filteredQuery(a, cfg)
	pairsB := filteredQuery(b, cfg)
	if !cfg.VaryOnKeyOrder {
		stableSortByKey(pairsA)
		stableSortByKey(pairsB)
	}
	if len(pairsA) != len(pairsB) {
		return false
	}
	for i := range pairsA {
		if pairsA[i].key != pairsB[i].key || pairsA[i].value != pairsB[i].value {
			return false
		}
	}
	return true
}

// EquivalentStrings parses a and b as URLs and reports whether they are
// equivalent modulo this variation config.
func (c Config) EquivalentStrings(a, b string) (bool, error) {
	ua, err := url.Parse(a)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	ub, err := url.Parse(b)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	return c.Equivalent(ua, ub), nil
}

// CacheKey returns a canonical cache-key string for u under this config.
// For any two URLs, Equivalent(a, b) is true if and only if
// CacheKey(a) == CacheKey(b).
func (c Config) CacheKey(u *url.URL) string {
	if u == nil {
		return ""
	}
	cfg := c.normalized()
	var b strings.Builder
	b.WriteString(strings.ToLower(u.Scheme))
	b.WriteString("://")
	b.WriteString(strings.ToLower(u.Hostname()))
	if port := canonicalPort(u); port != "" {
		b.WriteByte(':')
		b.WriteString(port)
	}
	b.WriteString(canonicalPath(u))
	if cfg.IsDefault() {
		if queryPresent(u) {
			b.WriteByte('?')
			b.WriteString(u.RawQuery)
		}
		return b.String()
	}
	pairs := filteredQuery(u, cfg)
	if !cfg.VaryOnKeyOrder {
		stableSortByKey(pairs)
	}
	b.WriteByte('?')
	for i, pair := range pairs {
		if i > 0 {
			b.WriteByte('&')
		}
		writeLengthPrefixed(&b, pair.key)
		b.WriteByte('=')
		writeLengthPrefixed(&b, pair.value)
	}
	return b.String()
}

func writeLengthPrefixed(b *strings.Builder, s string) {
	b.WriteString(fmt.Sprintf("%d:", len(s)))
	b.WriteString(s)
}

func sameOriginPath(a, b *url.URL) bool {
	if !strings.EqualFold(a.Scheme, b.Scheme) {
		return false
	}
	if !strings.EqualFold(a.Hostname(), b.Hostname()) {
		return false
	}
	if canonicalPort(a) != canonicalPort(b) {
		return false
	}
	return canonicalPath(a) == canonicalPath(b)
}

func canonicalPort(u *url.URL) string {
	port := u.Port()
	def := defaultPort(u.Scheme)
	if port == "" {
		return ""
	}
	if def != "" && port == def {
		return ""
	}
	return port
}

func defaultPort(scheme string) string {
	switch strings.ToLower(scheme) {
	case "http", "ws":
		return "80"
	case "https", "wss":
		return "443"
	case "ftp":
		return "21"
	default:
		return ""
	}
}

func canonicalPath(u *url.URL) string {
	path := u.EscapedPath()
	if path == "" {
		return "/"
	}
	return path
}

func queryPresent(u *url.URL) bool {
	return u.ForceQuery || u.RawQuery != ""
}

func rawQuery(u *url.URL) string {
	return u.RawQuery
}

func filteredQuery(u *url.URL, cfg Config) []queryPair {
	var pairs []queryPair
	if queryPresent(u) {
		pairs = parseURLEncoded([]byte(u.RawQuery))
	}
	switch {
	case cfg.NoVaryParams.IsList():
		return excludeParams(pairs, cfg.NoVaryParams)
	case cfg.VaryParams.IsList():
		return includeParams(pairs, cfg.VaryParams)
	default:
		return pairs
	}
}

func excludeParams(pairs []queryPair, noVary Params) []queryPair {
	if len(pairs) == 0 {
		return nil
	}
	out := make([]queryPair, 0, len(pairs))
	for _, pair := range pairs {
		if !noVary.contains(pair.key) {
			out = append(out, pair)
		}
	}
	return out
}

func includeParams(pairs []queryPair, vary Params) []queryPair {
	if len(pairs) == 0 {
		return nil
	}
	out := make([]queryPair, 0, len(pairs))
	for _, pair := range pairs {
		if vary.contains(pair.key) {
			out = append(out, pair)
		}
	}
	return out
}

func stableSortByKey(pairs []queryPair) {
	sort.SliceStable(pairs, func(i, j int) bool {
		return codeUnitLessThan(pairs[i].key, pairs[j].key)
	})
}
