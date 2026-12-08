package lazystr

import (
	"fmt"
	"log/slog"
)

// [Lazy] implements [fmt.Stringer]
var _ fmt.Stringer = Lazy{}

// [Lazy] implements [slog.LogValuer]
var _ slog.LogValuer = Lazy{}

// [stringer] implements [fmt.Stringer]
var _ fmt.Stringer = stringer("")

// Lazy is a Builder paired with an input. It implements [fmt.Stringer] and
// [slog.LogValuer], and renders only when String or LogValue is called, every time
// it is called. The zero value renders as "".
type Lazy struct {
	b   Builder
	src fmt.Stringer
}

// Bind pairs b with s without running anything. The result renders on String.
func (b Builder) Bind(s fmt.Stringer) Lazy {
	return Lazy{b: b, src: s}
}

// BindString pairs b with s without running anything. The result renders on String.
func (b Builder) BindString(s string) Lazy {
	return Lazy{b: b, src: stringer(s)}
}

// String renders the source through the Builder. It does not cache.
func (l Lazy) String() string {
	return l.b.Render(l.src)
}

// LogValue implements [slog.LogValuer], so a handler resolves a Lazy to a string
// attribute rather than relying on its fmt fallback. slog calls it only for a record
// that is actually handled, so a Lazy logged below the enabled level never renders.
func (l Lazy) LogValue() slog.Value {
	return slog.StringValue(l.String())
}

// stringer lifts a plain string into a fmt.Stringer for BindString.
type stringer string

func (s stringer) String() string {
	return string(s)
}
