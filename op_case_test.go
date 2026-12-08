package lazystr

import "testing"

func TestUpperMapsNonASCIILetters(t *testing.T) {
	assertRender(t, New().Upper(), "grün äö", "GRÜN ÄÖ")
}

func TestLowerMapsNonASCIILetters(t *testing.T) {
	assertRender(t, New().Lower(), "ÄÖÜ ABC", "äöü abc")
}
