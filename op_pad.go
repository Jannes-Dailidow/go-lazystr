package lazystr

import (
	"strings"
	"unicode/utf8"
)

// PadLeft prepends r until the result is width runes long. A string already that
// long or longer is left unchanged, never cut.
func (b Builder) PadLeft(width int, r rune) Builder {
	return b.Then(func(s string) string { return padding(s, width, r) + s })
}

// PadRight appends r until the result is width runes long. A string already that
// long or longer is left unchanged, never cut.
func (b Builder) PadRight(width int, r rune) Builder {
	return b.Then(func(s string) string { return s + padding(s, width, r) })
}

// padding returns the run of r that brings s up to width runes.
func padding(s string, width int, r rune) string {
	n := width - utf8.RuneCountInString(s)
	if n <= 0 {
		return ""
	}
	return strings.Repeat(string(r), n)
}
