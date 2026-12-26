package novarysearch

// Config is a URL variation config as defined by draft-ietf-httpbis-no-vary-search.
//
// Invariant: VaryParams is a list if and only if NoVaryParams is the wildcard,
// and NoVaryParams is a list if and only if VaryParams is the wildcard.
// [Default], [Parse], and [Obtain] always return configs that satisfy this
// invariant.
type Config struct {
	// NoVaryParams is either the wildcard or the list of query parameter names
	// that do not affect cache matching.
	NoVaryParams Params

	// VaryParams is either the wildcard or the list of query parameter names
	// that do affect cache matching.
	VaryParams Params

	// VaryOnKeyOrder reports whether the order of query parameters is
	// significant. The default is true.
	VaryOnKeyOrder bool
}

// Default returns the default URL variation config: no-vary params is an empty
// list, vary params is the wildcard, and vary on key order is true.
func Default() Config {
	return Config{
		NoVaryParams:   List(),
		VaryParams:     Wildcard(),
		VaryOnKeyOrder: true,
	}
}

// IsDefault reports whether c is equivalent to the default URL variation config.
//
// params=() with key order still significant is treated as default, matching
// the specification's conventional form of omitting the header.
func (c Config) IsDefault() bool {
	n := c.normalized()
	return n.VaryOnKeyOrder &&
		n.NoVaryParams.IsList() &&
		len(n.NoVaryParams.names) == 0 &&
		n.VaryParams.IsWildcard()
}

// Equal reports whether c and other describe the same variation config after
// normalization.
func (c Config) Equal(other Config) bool {
	a := c.normalized()
	b := other.normalized()
	return a.VaryOnKeyOrder == b.VaryOnKeyOrder &&
		a.NoVaryParams.equal(b.NoVaryParams) &&
		a.VaryParams.equal(b.VaryParams)
}

// normalized returns a copy of c that satisfies the data-model invariant.
// Invalid combinations fall back to the default config.
func (c Config) normalized() Config {
	out := Config{
		NoVaryParams:   c.NoVaryParams.clone(),
		VaryParams:     c.VaryParams.clone(),
		VaryOnKeyOrder: c.VaryOnKeyOrder,
	}
	switch {
	case out.NoVaryParams.IsWildcard() && out.VaryParams.IsList():
		return out
	case out.NoVaryParams.IsList() && out.VaryParams.IsWildcard():
		return out
	default:
		return Default()
	}
}
