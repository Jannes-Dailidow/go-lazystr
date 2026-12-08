package lazystr

import "testing"

func TestPadLeftFillsToTheWidth(t *testing.T) {
	assertRender(t, New().PadLeft(5, '0'), "42", "00042")
}

func TestPadRightFillsToTheWidth(t *testing.T) {
	assertRender(t, New().PadRight(5, '.'), "ab", "ab...")
}

func TestPadCountsRunesNotBytes(t *testing.T) {
	assertRender(t, New().PadRight(4, '_'), "äö", "äö__")
	assertRender(t, New().PadLeft(3, '·'), "x", "··x")
}

func TestPadNeverCuts(t *testing.T) {
	assertRender(t, New().PadLeft(2, ' '), "long", "long")
	assertRender(t, New().PadRight(-1, ' '), "x", "x")
}
