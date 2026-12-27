package novarysearch

import (
	"fmt"
	"net/http"
	"strings"
)

// Parse parses a No-Vary-Search header value as an RFC 9651 Structured Field
// Dictionary and converts it to a URL variation config.
//
// On invalid syntax or invalid member types or combinations, Parse returns
// (Default(), err). An empty value is treated as an empty dictionary and
// yields the default config with a nil error.
func Parse(header string) (Config, error) {
	dict, err := parseDictionary(header)
	if err != nil {
		return Default(), err
	}
	cfg, err := configFromDict(dict)
	if err != nil {
		return Default(), err
	}
	return cfg, nil
}

// Obtain combines all No-Vary-Search header lines per RFC 9651 dictionary
// rules and returns the resulting URL variation config.
//
// If the field is absent or invalid, Obtain returns [Default], matching the
// specification's "obtain a URL variation config" algorithm.
func Obtain(h http.Header) Config {
	if h == nil {
		return Default()
	}
	values := h.Values(HeaderName)
	if len(values) == 0 {
		return Default()
	}
	combined := strings.Join(values, ", ")
	cfg, err := Parse(combined)
	if err != nil {
		return Default()
	}
	return cfg
}

func configFromDict(dict sfvDict) (Config, error) {
	result := Config{VaryOnKeyOrder: true}

	if member, ok := dict.lookup("key-order"); ok {
		if member.isInner || member.item.bare.kind != sfvBoolean {
			return Default(), fmt.Errorf("%w: key-order must be a boolean", ErrInvalidHeader)
		}
		result.VaryOnKeyOrder = !member.item.bare.boolean
	}

	_, hasParams := dict.lookup("params")
	_, hasExcept := dict.lookup("except")
	if hasParams && hasExcept {
		return Default(), fmt.Errorf("%w: params and except cannot both be present", ErrInvalidHeader)
	}

	switch {
	case !hasParams && !hasExcept:
		result.NoVaryParams = List()
		result.VaryParams = Wildcard()
	case hasParams:
		names, err := stringInnerList(dict, "params")
		if err != nil {
			return Default(), err
		}
		parsed := make([]string, len(names))
		for i, name := range names {
			parsed[i] = parseKey(name)
		}
		result.NoVaryParams = List(parsed...)
		result.VaryParams = Wildcard()
	default:
		names, err := stringInnerList(dict, "except")
		if err != nil {
			return Default(), err
		}
		parsed := make([]string, len(names))
		for i, name := range names {
			parsed[i] = parseKey(name)
		}
		result.VaryParams = List(parsed...)
		result.NoVaryParams = Wildcard()
	}
	return result, nil
}

func stringInnerList(dict sfvDict, key string) ([]string, error) {
	member, ok := dict.lookup(key)
	if !ok {
		return nil, fmt.Errorf("%w: missing %s", ErrInvalidHeader, key)
	}
	if !member.isInner {
		return nil, fmt.Errorf("%w: %s must be an inner list", ErrInvalidHeader, key)
	}
	names := make([]string, 0, len(member.inner))
	for _, item := range member.inner {
		if item.bare.kind != sfvString {
			return nil, fmt.Errorf("%w: %s items must be strings", ErrInvalidHeader, key)
		}
		names = append(names, item.bare.str)
	}
	return names, nil
}
