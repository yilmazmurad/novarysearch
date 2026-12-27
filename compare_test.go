package novarysearch

import (
	"net/url"
	"testing"
)

func TestEquivalentDefaultRawQuery(t *testing.T) {
	t.Parallel()

	cfg := Default()
	mustEquiv(t, cfg, "https://example.com/a", "https://example.com/a", true)
	mustEquiv(t, cfg, "https://example.com/a", "https://example.com/a?", false)
	mustEquiv(t, cfg, "https://example.com/foo?a=b&&&c", "https://example.com/foo?a=b&c=", false)
	mustEquiv(t, cfg, "https://example.com/foo?a=x", "https://example.com/foo?a=x", true)
}

func TestEquivalentNonDefaultCanonicalization(t *testing.T) {
	t.Parallel()

	cfg, err := Parse("key-order")
	if err != nil {
		t.Fatal(err)
	}

	pairs := [][2]string{
		{"https://example.com/a", "https://example.com/a?"},
		{"https://example.com/?a=x", "https://example.com/?%61=%78"},
		{"https://example.com/?a=é", "https://example.com/?a=%C3%A9"},
		{"https://example.com/?a=%f6", "https://example.com/?a=%ef%bf%bd"},
		{"https://example.com/?a=x&&&&", "https://example.com/?a=x"},
		{"https://example.com/?a=", "https://example.com/?a"},
		{"https://example.com/?a=%20", "https://example.com/?a= &"},
		{"https://example.com/?a=+", "https://example.com/?a= &"},
	}
	for _, pair := range pairs {
		mustEquiv(t, cfg, pair[0], pair[1], true)
	}

	mustEquiv(t, cfg, "https://example.com/?a=%C3%A9", "https://example.com/?a=e%CC%81", false)
}

func TestEquivalentParseKeyURLs(t *testing.T) {
	t.Parallel()

	cfg, err := Parse(`params=("%C3%A9+%E6%B0%97")`)
	if err != nil {
		t.Fatal(err)
	}
	urls := []string{
		"https://example.com/?é 気=1",
		"https://example.com/?é+気=2",
		"https://example.com/?%C3%A9%20気=3",
		"https://example.com/?%C3%A9+%E6%B0%97=4",
	}
	for i := 0; i < len(urls); i++ {
		for j := i + 1; j < len(urls); j++ {
			mustEquiv(t, cfg, urls[i], urls[j], true)
		}
	}
	mustEquiv(t, cfg, "https://example.com/?é 気=1", "https://example.com/?other=1", false)
	mustEquiv(t, cfg, "https://example.com/?keep=1&é 気=1", "https://example.com/?keep=2", false)
	mustEquiv(t, cfg, "https://example.com/?keep=1&é 気=1", "https://example.com/?keep=1", true)
}

func TestEquivalentParamsAndExcept(t *testing.T) {
	t.Parallel()

	params, err := Parse(`params=("utm_source" "utm_medium")`)
	if err != nil {
		t.Fatal(err)
	}
	mustEquiv(t, params, "https://example.com/p?id=1&utm_source=a", "https://example.com/p?id=1&utm_source=b", true)
	mustEquiv(t, params, "https://example.com/p?id=1", "https://example.com/p?id=2", false)

	except, err := Parse(`except=("id")`)
	if err != nil {
		t.Fatal(err)
	}
	mustEquiv(t, except, "https://example.com/p?id=1&utm_source=a", "https://example.com/p?id=1&utm_source=b", true)
	mustEquiv(t, except, "https://example.com/p?id=1", "https://example.com/p?id=2", false)

	none, err := Parse("except=()")
	if err != nil {
		t.Fatal(err)
	}
	mustEquiv(t, none, "https://example.com/p?id=1", "https://example.com/p?id=2&x=y", true)
}

func TestEquivalentKeyOrderAndDuplicates(t *testing.T) {
	t.Parallel()

	ordered := Default()
	ignore, err := Parse("key-order")
	if err != nil {
		t.Fatal(err)
	}

	mustEquiv(t, ordered, "https://example.com/?a=1&b=2", "https://example.com/?b=2&a=1", false)
	mustEquiv(t, ignore, "https://example.com/?a=1&b=2", "https://example.com/?b=2&a=1", true)

	mustEquiv(t, ignore, "https://example.com/?a=1&b=2&a=3", "https://example.com/?b=2&a=1&a=3", true)
	mustEquiv(t, ignore, "https://example.com/?a=1&a=3", "https://example.com/?a=3&a=1", false)
}

func TestEquivalentUTF16SortOrder(t *testing.T) {
	t.Parallel()

	cfg, err := Parse("key-order")
	if err != nil {
		t.Fatal(err)
	}

	// U+1F600 GRINNING FACE is UTF-16 D83D DE00, which is code-unit less than
	// U+FF5E FULLWIDTH TILDE. UTF-8 / code-point order would reverse that.
	left := "https://example.com/?%F0%9F%98%80=1&%EF%BD%9E=2"
	right := "https://example.com/?%EF%BD%9E=2&%F0%9F%98%80=1"
	mustEquiv(t, cfg, left, right, true)

	if !codeUnitLessThan("😀", "～") {
		t.Fatal("expected supplementary-plane rune to sort before U+FF5E in UTF-16 order")
	}
	if "😀" < "～" {
		t.Fatal("Go string order should not match UTF-16 order for this pair")
	}
}

func TestEquivalentSchemeHostPortPath(t *testing.T) {
	t.Parallel()

	cfg := Default()
	mustEquiv(t, cfg, "HTTPS://EXAMPLE.COM/a", "https://example.com/a", true)
	mustEquiv(t, cfg, "https://example.com:443/a", "https://example.com/a", true)
	mustEquiv(t, cfg, "http://example.com:80/a", "http://example.com/a", true)
	mustEquiv(t, cfg, "https://example.com:444/a", "https://example.com/a", false)
	mustEquiv(t, cfg, "https://example.com/a", "https://example.com/b", false)
	mustEquiv(t, cfg, "https://example.com/a", "http://example.com/a", false)
	mustEquiv(t, cfg, "https://example.com/a", "https://other.example/a", false)
}

func TestEquivalentStringsAndNil(t *testing.T) {
	t.Parallel()

	ok, err := Default().EquivalentStrings("https://example.com/a", "https://example.com/a")
	if err != nil || !ok {
		t.Fatalf("EquivalentStrings = %v, %v", ok, err)
	}
	if _, err := Default().EquivalentStrings(":", "https://example.com"); err == nil {
		t.Fatal("expected invalid URL error")
	}
	if !Default().Equivalent(nil, nil) {
		t.Fatal("nil URLs should be equivalent to each other")
	}
	u, _ := url.Parse("https://example.com/")
	if Default().Equivalent(u, nil) {
		t.Fatal("nil and non-nil should not be equivalent")
	}
}

func TestCacheKeyEquivalenceProperty(t *testing.T) {
	t.Parallel()

	configs := []Config{Default()}
	for _, header := range []string{"key-order", `params=("utm_source")`, `except=("id")`, "except=()", `key-order, params=("q")`} {
		cfg, err := Parse(header)
		if err != nil {
			t.Fatalf("Parse(%q): %v", header, err)
		}
		configs = append(configs, cfg)
	}

	urls := []string{
		"https://example.com/a",
		"https://example.com/a?",
		"https://example.com/a?x=1",
		"https://example.com/a?x=1&utm_source=z",
		"https://example.com/a?utm_source=z&x=1",
		"https://example.com/a?id=1&foo=2",
		"https://example.com/a?id=1&foo=3",
		"https://EXAMPLE.com:443/a?x=1",
		"https://example.com/b?x=1",
		"https://example.com/a?a=x&&&&",
		"https://example.com/a?%61=%78",
		"http://example.com/a?x=1",
	}

	for _, cfg := range configs {
		for i := 0; i < len(urls); i++ {
			for j := 0; j < len(urls); j++ {
				ua := mustParseURL(t, urls[i])
				ub := mustParseURL(t, urls[j])
				eq := cfg.Equivalent(ua, ub)
				sameKey := cfg.CacheKey(ua) == cfg.CacheKey(ub)
				if eq != sameKey {
					t.Fatalf("config %q: Equivalent(%q,%q)=%v but CacheKey equal=%v\n  %q\n  %q",
						cfg.Format(), urls[i], urls[j], eq, sameKey, cfg.CacheKey(ua), cfg.CacheKey(ub))
				}
			}
		}
	}
}

func mustEquiv(t *testing.T, cfg Config, a, b string, want bool) {
	t.Helper()
	got, err := cfg.EquivalentStrings(a, b)
	if err != nil {
		t.Fatalf("EquivalentStrings(%q, %q): %v", a, b, err)
	}
	if got != want {
		t.Fatalf("Equivalent(%q, %q) = %v, want %v", a, b, got, want)
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", raw, err)
	}
	return u
}
