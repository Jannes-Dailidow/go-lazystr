package lazystr

import "testing"

func TestPrefixAndSuffixAddToTheEnds(t *testing.T) {
	assertRender(t, New().Prefix("> ").Suffix(";"), "x", "> x;")
}

func TestWrapAddsBothSides(t *testing.T) {
	assertRender(t, New().Wrap("<b>", "</b>"), "bold", "<b>bold</b>")
}

func TestQuoteEscapesLikeAGoLiteral(t *testing.T) {
	assertRender(t, New().Quote(), "say \"hi\"\n", `"say \"hi\"\n"`)
}

// Wrapping applies to the result so far, not to the original input.
func TestWrapSeesTheEarlierSteps(t *testing.T) {
	assertRender(t, New().TrimSpace().Wrap("[", "]"), "  x  ", "[x]")
}
