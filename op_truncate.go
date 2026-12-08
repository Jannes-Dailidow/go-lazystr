package lazystr

import "unicode/utf8"

// Truncate shortens to at most n runes, ellipsis included, and leaves a string that
// already fits unchanged. When the ellipsis alone does not fit, it is cut to n runes
// too. n <= 0 renders "".
func (b Builder) Truncate(n int, ellipsis string) Builder {
	return b.Then(func(s string) string {
		if n <= 0 {
			return ""
		}
		if utf8.RuneCountInString(s) <= n {
			return s
		}
		keep := n - utf8.RuneCountInString(ellipsis)
		if keep <= 0 {
			return string([]rune(ellipsis)[:n])
		}
		return string([]rune(s)[:keep]) + ellipsis
	})
}
