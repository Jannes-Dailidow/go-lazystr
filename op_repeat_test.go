package lazystr

import "testing"

func TestRepeatConcatenatesCopies(t *testing.T) {
	assertRender(t, New().Repeat(3), "ab", "ababab")
}

func TestRepeatZeroOrLessRendersEmptyWithoutPanicking(t *testing.T) {
	assertRender(t, New().Repeat(0), "ab", "")
	assertRender(t, New().Repeat(-2), "ab", "")
}
