package lazystr

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// [*counter] implements [fmt.Stringer]
var _ fmt.Stringer = (*counter)(nil)

// counter is a fmt.Stringer that records how often it was read.
type counter struct {
	calls int
	value string
}

func (c *counter) String() string {
	c.calls++
	return c.value
}

func TestBindRunsNothing(t *testing.T) {
	ran := 0
	b := New().Then(func(s string) string { ran++; return s })
	src := &counter{value: "x"}

	_ = b.Bind(src)

	if src.calls != 0 || ran != 0 {
		t.Fatalf("Bind must not render: source read %d times, chain ran %d times", src.calls, ran)
	}
}

func TestLazyRendersOnString(t *testing.T) {
	src := &counter{value: "x"}
	l := New().Upper().Bind(src)

	if got := l.String(); got != "X" {
		t.Fatalf("got %q", got)
	}
	if src.calls != 1 {
		t.Fatalf("want 1 read, got %d", src.calls)
	}
}

func TestLazyDoesNotCache(t *testing.T) {
	src := &counter{value: "a"}
	l := New().Upper().Bind(src)

	first := l.String()
	src.value = "b"
	second := l.String()

	if first != "A" || second != "B" || src.calls != 2 {
		t.Fatalf("got %q then %q after %d reads", first, second, src.calls)
	}
}

func TestLazyIsAStringerForFmt(t *testing.T) {
	got := fmt.Sprintf("<%v>", New().Wrap("(", ")").BindString("x"))
	if got != "<(x)>" {
		t.Fatalf("got %q", got)
	}
}

func TestTheZeroLazyRendersEmpty(t *testing.T) {
	if got := (Lazy{}).String(); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestLazyIsALogValuer(t *testing.T) {
	v := New().Upper().BindString("x").LogValue()
	if v.Kind() != slog.KindString || v.String() != "X" {
		t.Fatalf("got %v of kind %v", v, v.Kind())
	}
}

func TestSlogRendersALazyOnlyForAHandledRecord(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	src := &counter{value: "secret"}
	l := New().Upper().Bind(src)

	log.Debug("dropped", "v", l)
	if src.calls != 0 {
		t.Fatalf("a record below the level must not render, got %d reads", src.calls)
	}

	log.Info("kept", "v", l)
	if src.calls != 1 || !strings.Contains(buf.String(), "v=SECRET") {
		t.Fatalf("got %d reads, output %q", src.calls, buf.String())
	}
}
