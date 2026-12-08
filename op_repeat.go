package lazystr

import "strings"

// Repeat concatenates n copies. n <= 0 renders "", rather than panicking the way
// [strings.Repeat] does on a negative count.
func (b Builder) Repeat(n int) Builder {
	return b.Then(func(s string) string {
		if n <= 0 {
			return ""
		}
		return strings.Repeat(s, n)
	})
}
