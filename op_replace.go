package lazystr

import "strings"

// Replace replaces every non-overlapping occurrence of old with new. An empty old
// matches between every rune, as in [strings.ReplaceAll].
func (b Builder) Replace(old, new string) Builder {
	return b.Then(func(s string) string { return strings.ReplaceAll(s, old, new) })
}
