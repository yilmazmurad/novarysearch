package novarysearch

// Params is either the special wildcard value or a list of query parameter names.
//
// The zero value is an empty list, not a wildcard. Use [Wildcard] for the
// wildcard and [List] to build a list.
type Params struct {
	wildcard bool
	names    []string
}

// Wildcard returns a Params value that matches every query parameter name.
func Wildcard() Params {
	return Params{wildcard: true}
}

// List returns a Params value holding the given query parameter names.
// A nil or empty argument list produces an empty list, which is distinct from
// the wildcard.
func List(names ...string) Params {
	if len(names) == 0 {
		return Params{names: []string{}}
	}
	cp := make([]string, len(names))
	copy(cp, names)
	return Params{names: cp}
}

// IsWildcard reports whether p is the wildcard.
func (p Params) IsWildcard() bool {
	return p.wildcard
}

// IsList reports whether p is a list (including the empty list).
func (p Params) IsList() bool {
	return !p.wildcard
}

// Names returns a copy of the parameter names. It returns nil when p is the
// wildcard.
func (p Params) Names() []string {
	if p.wildcard {
		return nil
	}
	if len(p.names) == 0 {
		return []string{}
	}
	cp := make([]string, len(p.names))
	copy(cp, p.names)
	return cp
}

func (p Params) contains(name string) bool {
	if p.wildcard {
		return true
	}
	for _, n := range p.names {
		if n == name {
			return true
		}
	}
	return false
}

func (p Params) equal(other Params) bool {
	if p.wildcard != other.wildcard {
		return false
	}
	if p.wildcard {
		return true
	}
	if len(p.names) != len(other.names) {
		return false
	}
	for i := range p.names {
		if p.names[i] != other.names[i] {
			return false
		}
	}
	return true
}

func (p Params) clone() Params {
	if p.wildcard {
		return Wildcard()
	}
	return List(p.names...)
}
