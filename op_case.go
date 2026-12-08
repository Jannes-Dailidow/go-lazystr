package lazystr

import "strings"

// Upper maps every letter to upper case, as [strings.ToUpper] does.
func (b Builder) Upper() Builder {
	return b.Then(strings.ToUpper)
}

// Lower maps every letter to lower case, as [strings.ToLower] does.
func (b Builder) Lower() Builder {
	return b.Then(strings.ToLower)
}
