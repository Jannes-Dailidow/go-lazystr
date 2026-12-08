package lazystr

import "testing"

func TestReplaceReplacesEveryOccurrence(t *testing.T) {
	assertRender(t, New().Replace("-", "_"), "a-b-c", "a_b_c")
}

func TestReplaceWithEmptyNewDeletes(t *testing.T) {
	assertRender(t, New().Replace(" ", ""), "a b c", "abc")
}

func TestReplaceDoesNotOverlap(t *testing.T) {
	assertRender(t, New().Replace("aa", "b"), "aaa", "ba")
}
