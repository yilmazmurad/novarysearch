package novarysearch

import "errors"

// ErrInvalidHeader is returned by [Parse] when the header value is not a valid
// No-Vary-Search dictionary or violates the field's type and combination rules.
var ErrInvalidHeader = errors.New("novarysearch: invalid No-Vary-Search header")

// ErrInvalidURL is returned by [Config.EquivalentStrings] when either argument
// cannot be parsed as a URL.
var ErrInvalidURL = errors.New("novarysearch: invalid URL")
