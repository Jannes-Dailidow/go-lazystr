package lazystr

import "strings"

// TrimSpace removes leading and trailing white space, as [strings.TrimSpace] does.
func (b Builder) TrimSpace() Builder {
	return b.Then(strings.TrimSpace)
}

// Trim removes every leading and trailing rune contained in cutset.
func (b Builder) Trim(cutset string) Builder {
	return b.Then(func(s string) string { return strings.Trim(s, cutset) })
}

// TrimPrefix removes prefix once, if present.
func (b Builder) TrimPrefix(prefix string) Builder {
	return b.Then(func(s string) string { return strings.TrimPrefix(s, prefix) })
}

// TrimSuffix removes suffix once, if present.
func (b Builder) TrimSuffix(suffix string) Builder {
	return b.Then(func(s string) string { return strings.TrimSuffix(s, suffix) })
}
