package lazystr

import (
	"strings"
	"testing"
)

// assertRender fails the test when b does not render in as want.
func assertRender(t *testing.T, b Builder, in, want string) {
	t.Helper()
	if got := b.RenderString(in); got != want {
		t.Fatalf("RenderString(%q) = %q, want %q", in, got, want)
	}
}

func TestNewIsTheIdentity(t *testing.T) {
	assertRender(t, New(), " as is ", " as is ")
}

func TestTheNilBuilderIsTheIdentity(t *testing.T) {
	var b Builder
	assertRender(t, b, "x", "x")
	assertRender(t, b.Upper(), "x", "X")
	if got := b.BindString("y").String(); got != "y" {
		t.Fatalf("got %q", got)
	}
}

func TestThenRunsInChainOrder(t *testing.T) {
	b := New().Suffix("1").Suffix("2").Suffix("3")
	assertRender(t, b, "", "123")
}

func TestThenComposesTwoBuilders(t *testing.T) {
	clean := New().TrimSpace().Lower()
	tag := New().Wrap("[", "]")
	assertRender(t, clean.Then(tag), "  INFO ", "[info]")
}

func TestThenWithNilAddsNothing(t *testing.T) {
	assertRender(t, New().Upper().Then(nil), "a", "A")
}

// Branches from one stored base must not see each other.
func TestBranchesFromOneBaseAreIndependent(t *testing.T) {
	base := New().TrimSpace()
	loud := base.Upper()
	soft := base.Lower()

	assertRender(t, base, " Mixed ", "Mixed")
	assertRender(t, loud, " Mixed ", "MIXED")
	assertRender(t, soft, " Mixed ", "mixed")
}

// A slice of steps would alias here, a func type does not.
func TestManyBranchesFromALongBaseStayIndependent(t *testing.T) {
	base := New().Suffix("a").Suffix("b").Suffix("c")
	branches := make([]Builder, 5)
	for i := range branches {
		branches[i] = base.Suffix(strings.Repeat("!", i))
	}
	for i, b := range branches {
		assertRender(t, b, "", "abc"+strings.Repeat("!", i))
	}
}

func TestRenderReadsTheStringer(t *testing.T) {
	if got := New().Upper().Render(stringer("hi")); got != "HI" {
		t.Fatalf("got %q", got)
	}
}

func TestRenderTreatsANilStringerAsEmpty(t *testing.T) {
	if got := New().Default("none").Render(nil); got != "none" {
		t.Fatalf("got %q", got)
	}
}

func TestAStoredBuilderRendersManyInputs(t *testing.T) {
	b := New().TrimSpace().Upper()
	for in, want := range map[string]string{" a ": "A", "b": "B", "": ""} {
		assertRender(t, b, in, want)
	}
}
