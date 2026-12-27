package novarysearch

import "testing"

func TestParseKeyAlgorithm(t *testing.T) {
	t.Parallel()

	if got := parseKey("%C3%A9+%E6%B0%97"); got != "é 気" {
		t.Fatalf("parseKey = %q, want %q", got, "é 気")
	}
	if got := parseKey("utm_source"); got != "utm_source" {
		t.Fatalf("parseKey ascii = %q", got)
	}
}

func TestPercentDecodeLeavesMalformedEscapes(t *testing.T) {
	t.Parallel()

	if got := string(percentDecode([]byte("%"))); got != "%" {
		t.Fatalf("lone %% = %q", got)
	}
	if got := string(percentDecode([]byte("%2"))); got != "%2" {
		t.Fatalf("short escape = %q", got)
	}
	if got := string(percentDecode([]byte("%ZZ"))); got != "%ZZ" {
		t.Fatalf("non hex = %q", got)
	}
	if got := string(percentDecode([]byte("%2a"))); got != "*" {
		t.Fatalf("decoded = %q", got)
	}
}

func TestUTF8DecodeWithoutBOMKeepsBOM(t *testing.T) {
	t.Parallel()

	got := utf8DecodeWithoutBOM([]byte{0xEF, 0xBB, 0xBF, 'a'})
	if got != "\uFEFFa" {
		t.Fatalf("BOM decode = %q", got)
	}
	if got := utf8DecodeWithoutBOM([]byte{0xF6}); got != "\uFFFD" {
		t.Fatalf("invalid UTF-8 = %q", got)
	}
}

func TestParamsHelpers(t *testing.T) {
	t.Parallel()

	if !Wildcard().IsWildcard() || Wildcard().IsList() {
		t.Fatal("wildcard flags")
	}
	if List().IsWildcard() || !List("a").IsList() {
		t.Fatal("list flags")
	}
	if Wildcard().Names() != nil {
		t.Fatal("wildcard names should be nil")
	}
	names := List("a", "b").Names()
	names[0] = "mutated"
	if List("a", "b").Names()[0] != "a" {
		t.Fatal("Names should return a copy")
	}
}
