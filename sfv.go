package novarysearch

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Focused RFC 9651 Structured Field parser/serializer for dictionaries.
// Sufficient to parse and emit No-Vary-Search, including unknown members.

type sfvKind int

const (
	sfvInteger sfvKind = iota
	sfvDecimal
	sfvString
	sfvToken
	sfvBytes
	sfvBoolean
	sfvDate
	sfvDisplay
	sfvInnerList
)

type sfvBare struct {
	kind    sfvKind
	integer int64
	decimal float64
	str     string
	token   string
	bytes   []byte
	boolean bool
	display string
}

type sfvItem struct {
	bare   sfvBare
	params []sfvParam
}

type sfvParam struct {
	key   string
	value sfvBare
}

type sfvMember struct {
	isInner bool
	item    sfvItem
	inner   []sfvItem
	params  []sfvParam
}

type sfvDict struct {
	keys   []string
	values map[string]sfvMember
}

func (d sfvDict) lookup(key string) (sfvMember, bool) {
	m, ok := d.values[key]
	return m, ok
}

type sfvParser struct {
	s string
	i int
}

func parseDictionary(input string) (sfvDict, error) {
	if !isASCII(input) {
		return sfvDict{}, fmt.Errorf("%w: non-ASCII field value", ErrInvalidHeader)
	}
	p := &sfvParser{s: input}
	p.discardSP()
	dict, err := p.parseDictionary()
	if err != nil {
		return sfvDict{}, err
	}
	p.discardSP()
	if p.i != len(p.s) {
		return sfvDict{}, fmt.Errorf("%w: trailing data", ErrInvalidHeader)
	}
	return dict, nil
}

func (p *sfvParser) parseDictionary() (sfvDict, error) {
	dict := sfvDict{values: make(map[string]sfvMember)}
	for p.i < len(p.s) {
		key, err := p.parseKey()
		if err != nil {
			return sfvDict{}, err
		}
		var member sfvMember
		if p.i < len(p.s) && p.s[p.i] == '=' {
			p.i++
			member, err = p.parseItemOrInnerList()
			if err != nil {
				return sfvDict{}, err
			}
		} else {
			params, err := p.parseParameters()
			if err != nil {
				return sfvDict{}, err
			}
			member = sfvMember{
				item: sfvItem{
					bare:   sfvBare{kind: sfvBoolean, boolean: true},
					params: params,
				},
			}
		}
		if _, exists := dict.values[key]; !exists {
			dict.keys = append(dict.keys, key)
		}
		dict.values[key] = member
		p.discardOWS()
		if p.i >= len(p.s) {
			return dict, nil
		}
		if p.s[p.i] != ',' {
			return sfvDict{}, fmt.Errorf("%w: expected comma", ErrInvalidHeader)
		}
		p.i++
		p.discardOWS()
		if p.i >= len(p.s) {
			return sfvDict{}, fmt.Errorf("%w: trailing comma", ErrInvalidHeader)
		}
	}
	return dict, nil
}

func (p *sfvParser) parseItemOrInnerList() (sfvMember, error) {
	if p.i < len(p.s) && p.s[p.i] == '(' {
		return p.parseInnerList()
	}
	item, err := p.parseItem()
	if err != nil {
		return sfvMember{}, err
	}
	return sfvMember{item: item, params: item.params}, nil
}

func (p *sfvParser) parseInnerList() (sfvMember, error) {
	if p.i >= len(p.s) || p.s[p.i] != '(' {
		return sfvMember{}, fmt.Errorf("%w: expected inner list", ErrInvalidHeader)
	}
	p.i++
	var inner []sfvItem
	for p.i < len(p.s) {
		p.discardSP()
		if p.i < len(p.s) && p.s[p.i] == ')' {
			p.i++
			params, err := p.parseParameters()
			if err != nil {
				return sfvMember{}, err
			}
			return sfvMember{isInner: true, inner: inner, params: params}, nil
		}
		item, err := p.parseItem()
		if err != nil {
			return sfvMember{}, err
		}
		inner = append(inner, item)
		if p.i >= len(p.s) {
			return sfvMember{}, fmt.Errorf("%w: unterminated inner list", ErrInvalidHeader)
		}
		if p.s[p.i] != ' ' && p.s[p.i] != ')' {
			return sfvMember{}, fmt.Errorf("%w: expected space or ')' in inner list", ErrInvalidHeader)
		}
	}
	return sfvMember{}, fmt.Errorf("%w: unterminated inner list", ErrInvalidHeader)
}

func (p *sfvParser) parseItem() (sfvItem, error) {
	bare, err := p.parseBareItem()
	if err != nil {
		return sfvItem{}, err
	}
	params, err := p.parseParameters()
	if err != nil {
		return sfvItem{}, err
	}
	return sfvItem{bare: bare, params: params}, nil
}

func (p *sfvParser) parseBareItem() (sfvBare, error) {
	if p.i >= len(p.s) {
		return sfvBare{}, fmt.Errorf("%w: empty item", ErrInvalidHeader)
	}
	c := p.s[p.i]
	switch {
	case c == '-' || isDigit(c):
		return p.parseIntegerOrDecimal()
	case c == '"':
		s, err := p.parseString()
		if err != nil {
			return sfvBare{}, err
		}
		return sfvBare{kind: sfvString, str: s}, nil
	case isAlpha(c) || c == '*':
		tok, err := p.parseToken()
		if err != nil {
			return sfvBare{}, err
		}
		return sfvBare{kind: sfvToken, token: tok}, nil
	case c == ':':
		b, err := p.parseByteSequence()
		if err != nil {
			return sfvBare{}, err
		}
		return sfvBare{kind: sfvBytes, bytes: b}, nil
	case c == '?':
		v, err := p.parseBoolean()
		if err != nil {
			return sfvBare{}, err
		}
		return sfvBare{kind: sfvBoolean, boolean: v}, nil
	case c == '@':
		n, err := p.parseDate()
		if err != nil {
			return sfvBare{}, err
		}
		return sfvBare{kind: sfvDate, integer: n}, nil
	case c == '%':
		s, err := p.parseDisplayString()
		if err != nil {
			return sfvBare{}, err
		}
		return sfvBare{kind: sfvDisplay, display: s}, nil
	default:
		return sfvBare{}, fmt.Errorf("%w: unrecognized item type", ErrInvalidHeader)
	}
}

func (p *sfvParser) parseParameters() ([]sfvParam, error) {
	var params []sfvParam
	index := make(map[string]int)
	for p.i < len(p.s) && p.s[p.i] == ';' {
		p.i++
		p.discardSP()
		key, err := p.parseKey()
		if err != nil {
			return nil, err
		}
		value := sfvBare{kind: sfvBoolean, boolean: true}
		if p.i < len(p.s) && p.s[p.i] == '=' {
			p.i++
			value, err = p.parseBareItem()
			if err != nil {
				return nil, err
			}
		}
		if i, ok := index[key]; ok {
			params[i].value = value
		} else {
			index[key] = len(params)
			params = append(params, sfvParam{key: key, value: value})
		}
	}
	return params, nil
}

func (p *sfvParser) parseKey() (string, error) {
	if p.i >= len(p.s) {
		return "", fmt.Errorf("%w: empty key", ErrInvalidHeader)
	}
	c := p.s[p.i]
	if !isLcalpha(c) && c != '*' {
		return "", fmt.Errorf("%w: invalid key", ErrInvalidHeader)
	}
	start := p.i
	p.i++
	for p.i < len(p.s) {
		c = p.s[p.i]
		if isLcalpha(c) || isDigit(c) || c == '_' || c == '-' || c == '.' || c == '*' {
			p.i++
			continue
		}
		break
	}
	return p.s[start:p.i], nil
}

func (p *sfvParser) parseIntegerOrDecimal() (sfvBare, error) {
	sign := int64(1)
	if p.i < len(p.s) && p.s[p.i] == '-' {
		sign = -1
		p.i++
	}
	if p.i >= len(p.s) || !isDigit(p.s[p.i]) {
		return sfvBare{}, fmt.Errorf("%w: invalid number", ErrInvalidHeader)
	}
	start := p.i
	isDecimal := false
	for p.i < len(p.s) {
		c := p.s[p.i]
		if isDigit(c) {
			p.i++
			continue
		}
		if !isDecimal && c == '.' {
			if p.i-start > 12 {
				return sfvBare{}, fmt.Errorf("%w: decimal integer part too long", ErrInvalidHeader)
			}
			isDecimal = true
			p.i++
			continue
		}
		break
	}
	num := p.s[start:p.i]
	if !isDecimal {
		if len(num) > 15 {
			return sfvBare{}, fmt.Errorf("%w: integer too long", ErrInvalidHeader)
		}
		n, err := strconv.ParseInt(num, 10, 64)
		if err != nil {
			return sfvBare{}, fmt.Errorf("%w: invalid integer", ErrInvalidHeader)
		}
		return sfvBare{kind: sfvInteger, integer: n * sign}, nil
	}
	if len(num) > 16 {
		return sfvBare{}, fmt.Errorf("%w: decimal too long", ErrInvalidHeader)
	}
	if strings.HasSuffix(num, ".") {
		return sfvBare{}, fmt.Errorf("%w: decimal missing fractional digits", ErrInvalidHeader)
	}
	dot := strings.IndexByte(num, '.')
	if len(num)-dot-1 > 3 {
		return sfvBare{}, fmt.Errorf("%w: too many fractional digits", ErrInvalidHeader)
	}
	f, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return sfvBare{}, fmt.Errorf("%w: invalid decimal", ErrInvalidHeader)
	}
	return sfvBare{kind: sfvDecimal, decimal: f * float64(sign)}, nil
}

func (p *sfvParser) parseString() (string, error) {
	if p.i >= len(p.s) || p.s[p.i] != '"' {
		return "", fmt.Errorf("%w: expected string", ErrInvalidHeader)
	}
	p.i++
	var b strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		p.i++
		if c == '\\' {
			if p.i >= len(p.s) {
				return "", fmt.Errorf("%w: truncated escape", ErrInvalidHeader)
			}
			n := p.s[p.i]
			p.i++
			if n != '"' && n != '\\' {
				return "", fmt.Errorf("%w: invalid escape", ErrInvalidHeader)
			}
			b.WriteByte(n)
			continue
		}
		if c == '"' {
			return b.String(), nil
		}
		if c < 0x20 || c >= 0x7f {
			return "", fmt.Errorf("%w: invalid string character", ErrInvalidHeader)
		}
		b.WriteByte(c)
	}
	return "", fmt.Errorf("%w: unterminated string", ErrInvalidHeader)
}

func (p *sfvParser) parseToken() (string, error) {
	if p.i >= len(p.s) {
		return "", fmt.Errorf("%w: expected token", ErrInvalidHeader)
	}
	c := p.s[p.i]
	if !isAlpha(c) && c != '*' {
		return "", fmt.Errorf("%w: invalid token", ErrInvalidHeader)
	}
	start := p.i
	p.i++
	for p.i < len(p.s) {
		c = p.s[p.i]
		if isTchar(c) || c == ':' || c == '/' {
			p.i++
			continue
		}
		break
	}
	return p.s[start:p.i], nil
}

func (p *sfvParser) parseByteSequence() ([]byte, error) {
	if p.i >= len(p.s) || p.s[p.i] != ':' {
		return nil, fmt.Errorf("%w: expected byte sequence", ErrInvalidHeader)
	}
	p.i++
	start := p.i
	for p.i < len(p.s) && p.s[p.i] != ':' {
		c := p.s[p.i]
		if !isAlpha(c) && !isDigit(c) && c != '+' && c != '/' && c != '=' {
			return nil, fmt.Errorf("%w: invalid byte sequence", ErrInvalidHeader)
		}
		p.i++
	}
	if p.i >= len(p.s) {
		return nil, fmt.Errorf("%w: unterminated byte sequence", ErrInvalidHeader)
	}
	content := p.s[start:p.i]
	p.i++
	decoded, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(content)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid base64", ErrInvalidHeader)
		}
	}
	return decoded, nil
}

func (p *sfvParser) parseBoolean() (bool, error) {
	if p.i >= len(p.s) || p.s[p.i] != '?' {
		return false, fmt.Errorf("%w: expected boolean", ErrInvalidHeader)
	}
	p.i++
	if p.i >= len(p.s) {
		return false, fmt.Errorf("%w: truncated boolean", ErrInvalidHeader)
	}
	switch p.s[p.i] {
	case '1':
		p.i++
		return true, nil
	case '0':
		p.i++
		return false, nil
	default:
		return false, fmt.Errorf("%w: invalid boolean", ErrInvalidHeader)
	}
}

func (p *sfvParser) parseDate() (int64, error) {
	if p.i >= len(p.s) || p.s[p.i] != '@' {
		return 0, fmt.Errorf("%w: expected date", ErrInvalidHeader)
	}
	p.i++
	bare, err := p.parseIntegerOrDecimal()
	if err != nil {
		return 0, err
	}
	if bare.kind != sfvInteger {
		return 0, fmt.Errorf("%w: date must be an integer", ErrInvalidHeader)
	}
	return bare.integer, nil
}

func (p *sfvParser) parseDisplayString() (string, error) {
	if p.i+1 >= len(p.s) || p.s[p.i] != '%' || p.s[p.i+1] != '"' {
		return "", fmt.Errorf("%w: expected display string", ErrInvalidHeader)
	}
	p.i += 2
	var raw []byte
	for p.i < len(p.s) {
		c := p.s[p.i]
		p.i++
		if c < 0x20 || c >= 0x7f {
			return "", fmt.Errorf("%w: invalid display string character", ErrInvalidHeader)
		}
		if c == '%' {
			if p.i+1 >= len(p.s) {
				return "", fmt.Errorf("%w: truncated display string escape", ErrInvalidHeader)
			}
			h1, h2 := p.s[p.i], p.s[p.i+1]
			if !isLowerHex(h1) || !isLowerHex(h2) {
				return "", fmt.Errorf("%w: invalid display string escape", ErrInvalidHeader)
			}
			raw = append(raw, unhex(h1)<<4|unhex(h2))
			p.i += 2
			continue
		}
		if c == '"' {
			if !utf8.Valid(raw) {
				return "", fmt.Errorf("%w: invalid display string UTF-8", ErrInvalidHeader)
			}
			return string(raw), nil
		}
		raw = append(raw, c)
	}
	return "", fmt.Errorf("%w: unterminated display string", ErrInvalidHeader)
}

func (p *sfvParser) discardSP() {
	for p.i < len(p.s) && p.s[p.i] == ' ' {
		p.i++
	}
}

func (p *sfvParser) discardOWS() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t') {
		p.i++
	}
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isLcalpha(c byte) bool { return c >= 'a' && c <= 'z' }

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isTchar(c byte) bool {
	if isAlpha(c) || isDigit(c) {
		return true
	}
	switch c {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	default:
		return false
	}
}

func isLowerHex(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f')
}

func unhex(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	default:
		return 0
	}
}

func serializeSFVString(s string) (string, error) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c >= 0x7f {
			return "", fmt.Errorf("%w: string is not ASCII", ErrInvalidHeader)
		}
	}
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' || c == '"' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	b.WriteByte('"')
	return b.String(), nil
}
