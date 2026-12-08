package lazystr

import "testing"

func TestTrimSpaceRemovesAllKindsOfWhiteSpace(t *testing.T) {
	assertRender(t, New().TrimSpace(), "\t\n x y \r\n", "x y")
}

func TestTrimRemovesEveryRuneOfTheCutset(t *testing.T) {
	assertRender(t, New().Trim("-*"), "*-*a-b*-", "a-b")
}

func TestTrimPrefixRemovesOnlyOnce(t *testing.T) {
	assertRender(t, New().TrimPrefix("ab"), "ababc", "abc")
}

func TestTrimSuffixLeavesAMissingSuffixAlone(t *testing.T) {
	assertRender(t, New().TrimSuffix(".go"), "main.rs", "main.rs")
	assertRender(t, New().TrimSuffix(".go"), "main.go", "main")
}
