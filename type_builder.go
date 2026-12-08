package lazystr

import "fmt"

// Builder is a stored chain of string operations. Every method returns a new
// Builder and leaves its receiver unchanged. The zero value is the identity.
type Builder func(string) string

// New returns the identity Builder, the start of a chain.
func New() Builder {
	return func(s string) string { return s }
}

// Then returns a Builder that runs fn after b. Every other operation is built on it,
// and since a Builder is a func(string) string, it also composes two Builders. A nil
// fn adds nothing.
func (b Builder) Then(fn func(string) string) Builder {
	if fn == nil {
		return b
	}
	if b == nil {
		return fn
	}
	return func(s string) string { return fn(b(s)) }
}

// Render runs s.String() through the chain. A nil s renders as "".
func (b Builder) Render(s fmt.Stringer) string {
	if s == nil {
		return b.apply("")
	}
	return b.apply(s.String())
}

// RenderString runs s through the chain.
func (b Builder) RenderString(s string) string {
	return b.apply(s)
}

// apply runs the chain, treating a nil Builder as the identity.
func (b Builder) apply(s string) string {
	if b == nil {
		return s
	}
	return b(s)
}
