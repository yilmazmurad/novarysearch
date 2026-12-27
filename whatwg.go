package novarysearch

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// percentDecode implements the WHATWG URL percent-decode algorithm.
// Malformed escapes are left as literal bytes.
func percentDecode(input []byte) []byte {
	out := make([]byte, 0, len(input))
	for i := 0; i < len(input); i++ {
		if input[i] != '%' {
			out = append(out, input[i])
			continue
		}
		if i+2 >= len(input) || !isHex(input[i+1]) || !isHex(input[i+2]) {
			out = append(out, input[i])
			continue
		}
		out = append(out, unhex(input[i+1])<<4|unhex(input[i+2]))
		i += 2
	}
	return out
}

func isHex(c byte) bool {
	return isDigit(c) || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f')
}

// utf8DecodeWithoutBOM implements WHATWG Encoding UTF-8 decode without BOM
// using replacement error mode. A leading BOM is preserved as U+FEFF.
func utf8DecodeWithoutBOM(input []byte) string {
	var b strings.Builder
	b.Grow(len(input))
	for len(input) > 0 {
		r, size := utf8.DecodeRune(input)
		if r == utf8.RuneError && size == 1 {
			b.WriteRune('\uFFFD')
			input = input[1:]
			continue
		}
		b.WriteRune(r)
		input = input[size:]
	}
	return b.String()
}

func replacePlusWithSpace(b []byte) {
	for i := range b {
		if b[i] == '+' {
			b[i] = ' '
		}
	}
}

// parseKey implements draft-ietf-httpbis-no-vary-search "parse a key".
func parseKey(keyString string) string {
	keyBytes := []byte(keyString)
	replacePlusWithSpace(keyBytes)
	return utf8DecodeWithoutBOM(percentDecode(keyBytes))
}

type queryPair struct {
	key   string
	value string
}

// parseURLEncoded implements the WHATWG application/x-www-form-urlencoded parser.
func parseURLEncoded(input []byte) []queryPair {
	if len(input) == 0 {
		return nil
	}
	var out []queryPair
	start := 0
	for i := 0; i <= len(input); i++ {
		if i < len(input) && input[i] != '&' {
			continue
		}
		seq := input[start:i]
		start = i + 1
		if len(seq) == 0 {
			continue
		}
		name, value := seq, []byte(nil)
		for j := 0; j < len(seq); j++ {
			if seq[j] == '=' {
				name = seq[:j]
				value = seq[j+1:]
				break
			}
		}
		nameCopy := append([]byte(nil), name...)
		valueCopy := append([]byte(nil), value...)
		replacePlusWithSpace(nameCopy)
		replacePlusWithSpace(valueCopy)
		out = append(out, queryPair{
			key:   utf8DecodeWithoutBOM(percentDecode(nameCopy)),
			value: utf8DecodeWithoutBOM(percentDecode(valueCopy)),
		})
	}
	return out
}

// codeUnitLessThan implements WHATWG Infra UTF-16 code-unit less-than.
func codeUnitLessThan(a, b string) bool {
	ua := utf16.Encode([]rune(a))
	ub := utf16.Encode([]rune(b))
	n := len(ua)
	if len(ub) < n {
		n = len(ub)
	}
	for i := 0; i < n; i++ {
		if ua[i] != ub[i] {
			return ua[i] < ub[i]
		}
	}
	return len(ua) < len(ub)
}

func encodeNoVaryKey(name string) string {
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if shouldPercentEncodeKeyByte(c) {
			b.WriteByte('%')
			b.WriteByte(upperHex(c >> 4))
			b.WriteByte(upperHex(c & 0x0f))
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func shouldPercentEncodeKeyByte(c byte) bool {
	if c < 0x21 || c >= 0x7f {
		return true
	}
	switch c {
	case '%', '+', '"', '\\':
		return true
	default:
		return false
	}
}

func upperHex(n byte) byte {
	if n < 10 {
		return '0' + n
	}
	return 'A' + (n - 10)
}
