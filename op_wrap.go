package lazystr

import "strconv"

// Prefix puts p in front.
func (b Builder) Prefix(p string) Builder {
	return b.Then(func(s string) string { return p + s })
}

// Suffix puts p at the end.
func (b Builder) Suffix(p string) Builder {
	return b.Then(func(s string) string { return s + p })
}

// Wrap puts left in front and right at the end.
func (b Builder) Wrap(left, right string) Builder {
	return b.Then(func(s string) string { return left + s + right })
}

// Quote renders a double-quoted Go string literal, escaping as [strconv.Quote] does.
func (b Builder) Quote() Builder {
	return b.Then(strconv.Quote)
}
