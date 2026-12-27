package novarysearch

import (
	"errors"
	"net/http"
	"testing"
)

func TestParseSpecValidExamples(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		header         string
		noVaryWildcard bool
		noVary         []string
		varyWildcard   bool
		vary           []string
		varyOnKeyOrder bool
	}{
		{
			name:           "key-order",
			header:         "key-order",
			noVary:         []string{},
			varyWildcard:   true,
			varyOnKeyOrder: false,
		},
		{
			name:           "key-order=?1",
			header:         "key-order=?1",
			noVary:         []string{},
			varyWildcard:   true,
			varyOnKeyOrder: false,
		},
		{
			name:           `params=("a")`,
			header:         `params=("a")`,
			noVary:         []string{"a"},
			varyWildcard:   true,
			varyOnKeyOrder: true,
		},
		{
			name:           `except=("x")`,
			header:         `except=("x")`,
			noVaryWildcard: true,
			vary:           []string{"x"},
			varyOnKeyOrder: true,
		},
		{
			name:           "params=()",
			header:         "params=()",
			noVary:         []string{},
			varyWildcard:   true,
			varyOnKeyOrder: true,
		},
		{
			name:           "except=()",
			header:         "except=()",
			noVaryWildcard: true,
			vary:           []string{},
			varyOnKeyOrder: true,
		},
		{
			name:           "key-order=?0 is default",
			header:         "key-order=?0",
			noVary:         []string{},
			varyWildcard:   true,
			varyOnKeyOrder: true,
		},
		{
			name:           "except then key-order",
			header:         `except=("x"), key-order`,
			noVaryWildcard: true,
			vary:           []string{"x"},
			varyOnKeyOrder: false,
		},
		{
			name:           "conventional key-order except",
			header:         `key-order, except=("x")`,
			noVaryWildcard: true,
			vary:           []string{"x"},
			varyOnKeyOrder: false,
		},
		{
			name:           "utm params",
			header:         `params=("utm_source" "utm_medium" "utm_campaign")`,
			noVary:         []string{"utm_source", "utm_medium", "utm_campaign"},
			varyWildcard:   true,
			varyOnKeyOrder: true,
		},
		{
			name:           "unknown keys ignored",
			header:         `future=1, params=("a"), extra=(foo)`,
			noVary:         []string{"a"},
			varyWildcard:   true,
			varyOnKeyOrder: true,
		},
		{
			name:           "parameters on items and inner lists ignored",
			header:         `params=("a";x "b";y=1);z, key-order;ignored`,
			noVary:         []string{"a", "b"},
			varyWildcard:   true,
			varyOnKeyOrder: false,
		},
		{
			name:           "duplicate dictionary keys keep last",
			header:         `params=("a"), params=("b")`,
			noVary:         []string{"b"},
			varyWildcard:   true,
			varyOnKeyOrder: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := Parse(tt.header)
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tt.header, err)
			}
			assertConfig(t, cfg, tt.noVaryWildcard, tt.noVary, tt.varyWildcard, tt.vary, tt.varyOnKeyOrder)
		})
	}
}

func TestParseSpecInvalidExamples(t *testing.T) {
	t.Parallel()

	headers := []string{
		`key-order="not a boolean"`,
		`params="not an inner list"`,
		`params=(not-a-string)`,
		`params=?0`,
		`params=?1`,
		`params=?1, except=("x")`,
		`params=("a"), except=("x")`,
		`params=(), except=()`,
		`except="not an inner list"`,
		`except=(not-a-string)`,
		`except=?1`,
		`key-order=1`,
		`params=("unterminated)`,
		`PARAMS=("a")`,
		"params=(\"a\"\t\"b\")",
	}

	for _, header := range headers {
		t.Run(header, func(t *testing.T) {
			t.Parallel()
			cfg, err := Parse(header)
			if err == nil {
				t.Fatalf("Parse(%q) expected error", header)
			}
			if !errors.Is(err, ErrInvalidHeader) {
				t.Fatalf("Parse(%q) error = %v, want ErrInvalidHeader", header, err)
			}
			if !cfg.Equal(Default()) {
				t.Fatalf("Parse(%q) config = %#v, want default", header, cfg)
			}
		})
	}
}

func TestParseKeyExample(t *testing.T) {
	t.Parallel()

	cfg, err := Parse(`params=("%C3%A9+%E6%B0%97")`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := cfg.NoVaryParams.Names()
	if len(got) != 1 || got[0] != "é 気" {
		t.Fatalf("parsed key = %#v, want [é 気]", got)
	}
}

func TestParseEmptyAndWhitespace(t *testing.T) {
	t.Parallel()

	for _, header := range []string{"", "   "} {
		cfg, err := Parse(header)
		if err != nil {
			t.Fatalf("Parse(%q): %v", header, err)
		}
		if !cfg.Equal(Default()) {
			t.Fatalf("Parse(%q) = %#v, want default", header, cfg)
		}
	}
}

func TestObtain(t *testing.T) {
	t.Parallel()

	t.Run("absent", func(t *testing.T) {
		t.Parallel()
		if !Obtain(nil).Equal(Default()) {
			t.Fatal("nil header should yield default")
		}
		if !Obtain(http.Header{}).Equal(Default()) {
			t.Fatal("missing field should yield default")
		}
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		h := http.Header{}
		h.Set(HeaderName, `params=?1`)
		if !Obtain(h).Equal(Default()) {
			t.Fatal("invalid field should yield default")
		}
	})

	t.Run("multi header combine", func(t *testing.T) {
		t.Parallel()
		h := http.Header{}
		h.Add(HeaderName, "key-order")
		h.Add(HeaderName, `params=("utm_source")`)
		cfg := Obtain(h)
		assertConfig(t, cfg, false, []string{"utm_source"}, true, nil, false)
	})

	t.Run("multi header later key wins", func(t *testing.T) {
		t.Parallel()
		h := http.Header{}
		h.Add(HeaderName, `params=("a")`)
		h.Add(HeaderName, `params=("b")`)
		cfg := Obtain(h)
		assertConfig(t, cfg, false, []string{"b"}, true, nil, true)
	})
}

func TestFormatAndRoundTrip(t *testing.T) {
	t.Parallel()

	if got := Default().Format(); got != "" {
		t.Fatalf("Default().Format() = %q, want empty", got)
	}
	if got := Default().String(); got != "" {
		t.Fatalf("Default().String() = %q, want empty", got)
	}

	tests := []struct {
		cfg  Config
		want string
	}{
		{Config{NoVaryParams: List(), VaryParams: Wildcard(), VaryOnKeyOrder: false}, "key-order"},
		{Config{NoVaryParams: List("a", "b"), VaryParams: Wildcard(), VaryOnKeyOrder: true}, `params=("a" "b")`},
		{Config{NoVaryParams: Wildcard(), VaryParams: List("id"), VaryOnKeyOrder: true}, `except=("id")`},
		{Config{NoVaryParams: List("utm_source"), VaryParams: Wildcard(), VaryOnKeyOrder: false}, `key-order, params=("utm_source")`},
		{Config{NoVaryParams: Wildcard(), VaryParams: List(), VaryOnKeyOrder: true}, "except=()"},
		{Config{NoVaryParams: List(), VaryParams: Wildcard(), VaryOnKeyOrder: true}, ""},
	}
	for _, tt := range tests {
		if got := tt.cfg.Format(); got != tt.want {
			t.Errorf("Format() = %q, want %q", got, tt.want)
		}
	}

	roundTrip := []Config{
		Default(),
		{NoVaryParams: List(), VaryParams: Wildcard(), VaryOnKeyOrder: false},
		{NoVaryParams: List("utm_source", "utm_medium"), VaryParams: Wildcard(), VaryOnKeyOrder: true},
		{NoVaryParams: Wildcard(), VaryParams: List("id", "page"), VaryOnKeyOrder: false},
		{NoVaryParams: Wildcard(), VaryParams: List(), VaryOnKeyOrder: true},
		{NoVaryParams: List("é 気", `a"b`, `c\d`, "100%", "a+b"), VaryParams: Wildcard(), VaryOnKeyOrder: true},
	}
	for _, cfg := range roundTrip {
		formatted := cfg.Format()
		parsed, err := Parse(formatted)
		if formatted == "" {
			parsed, err = Parse("")
		}
		if err != nil {
			t.Fatalf("Parse(%q): %v", formatted, err)
		}
		if !parsed.Equal(cfg) {
			t.Fatalf("round trip %#v -> %q -> %#v", cfg, formatted, parsed)
		}
	}
}

func assertConfig(t *testing.T, cfg Config, noVaryWildcard bool, noVary []string, varyWildcard bool, vary []string, varyOnKeyOrder bool) {
	t.Helper()
	if cfg.VaryOnKeyOrder != varyOnKeyOrder {
		t.Fatalf("VaryOnKeyOrder = %v, want %v", cfg.VaryOnKeyOrder, varyOnKeyOrder)
	}
	if cfg.NoVaryParams.IsWildcard() != noVaryWildcard {
		t.Fatalf("NoVaryParams wildcard = %v, want %v", cfg.NoVaryParams.IsWildcard(), noVaryWildcard)
	}
	if cfg.VaryParams.IsWildcard() != varyWildcard {
		t.Fatalf("VaryParams wildcard = %v, want %v", cfg.VaryParams.IsWildcard(), varyWildcard)
	}
	if !noVaryWildcard {
		got := cfg.NoVaryParams.Names()
		if !stringSliceEqual(got, noVary) {
			t.Fatalf("NoVaryParams = %#v, want %#v", got, noVary)
		}
	}
	if !varyWildcard {
		got := cfg.VaryParams.Names()
		if !stringSliceEqual(got, vary) {
			t.Fatalf("VaryParams = %#v, want %#v", got, vary)
		}
	}
}

func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
