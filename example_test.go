package lazystr_test

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/jannes-dailidow/go-lazystr"
)

type userID int

// [userID] implements [fmt.Stringer]
var _ fmt.Stringer = userID(0)

func (u userID) String() string { return fmt.Sprintf("  u%d  ", int(u)) }

// A Builder is defined once, stored, and rendered over any number of inputs.
func Example_stored() {
	tag := lazystr.New().TrimSpace().Upper().Wrap("[", "]")

	fmt.Println(tag.RenderString(" info "))
	fmt.Println(tag.RenderString("warn"))
	fmt.Println(tag.Render(userID(7)))
	// Output:
	// [INFO]
	// [WARN]
	// [U7]
}

// Bind defers the work: nothing renders until String is called, here by fmt.
func Example_lazy() {
	short := lazystr.New().TrimSpace().Truncate(8, "…")

	l := short.Bind(userID(123456789))
	fmt.Println("bound, nothing rendered yet")
	fmt.Println(l)
	// Output:
	// bound, nothing rendered yet
	// u123456…
}

// Branches from one stored base never affect each other.
func Example_branch() {
	base := lazystr.New().TrimSpace()
	loud := base.Upper().Suffix("!")
	soft := base.Lower()

	fmt.Println(base.RenderString(" Hello "), loud.RenderString(" Hello "), soft.RenderString(" Hello "))
	// Output: Hello HELLO! hello
}

// Then accepts any func(string) string, including another Builder.
func Example_then() {
	clean := lazystr.New().TrimSpace().Default("n/a")
	column := clean.Then(strings.ToLower).PadRight(6, '.').Suffix("|")

	fmt.Println(column.RenderString(" ID "))
	fmt.Println(column.RenderString("   "))
	// Output:
	// id....|
	// n/a...|
}

// A Lazy is a slog.LogValuer: it renders only for a record the handler keeps.
func Example_slog() {
	h := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})
	log := slog.New(h)
	user := lazystr.New().TrimSpace().Upper().Bind(userID(7))

	log.Debug("dropped, never rendered", "user", user)
	log.Info("login", "user", user)
	// Output: level=INFO msg=login user=U7
}
