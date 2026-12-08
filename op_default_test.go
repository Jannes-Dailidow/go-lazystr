package lazystr

import "testing"

func TestDefaultReplacesOnlyTheEmptyString(t *testing.T) {
	assertRender(t, New().Default("-"), "", "-")
	assertRender(t, New().Default("-"), "x", "x")
	assertRender(t, New().Default("-"), " ", " ")
}

func TestDefaultAfterTrimSpaceCatchesBlankInput(t *testing.T) {
	assertRender(t, New().TrimSpace().Default("-"), "  \t", "-")
}
