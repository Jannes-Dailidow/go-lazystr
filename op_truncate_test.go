package lazystr

import "testing"

func TestTruncateLeavesAFittingStringAlone(t *testing.T) {
	assertRender(t, New().Truncate(5, "…"), "hello", "hello")
}

func TestTruncateCountsTheEllipsis(t *testing.T) {
	assertRender(t, New().Truncate(5, "..."), "hello world", "he...")
}

func TestTruncateCountsRunesNotBytes(t *testing.T) {
	assertRender(t, New().Truncate(4, "…"), "äöüßxyz", "äöü…")
}

func TestTruncateCutsAnEllipsisThatDoesNotFit(t *testing.T) {
	assertRender(t, New().Truncate(2, "..."), "hello", "..")
}

func TestTruncateWithoutEllipsisJustCuts(t *testing.T) {
	assertRender(t, New().Truncate(3, ""), "hello", "hel")
}

func TestTruncateToZeroOrLessRendersEmpty(t *testing.T) {
	assertRender(t, New().Truncate(0, "…"), "hello", "")
	assertRender(t, New().Truncate(-1, "…"), "hello", "")
}
