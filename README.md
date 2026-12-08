# go-lazystr

Chain string operations into a builder, keep it around, and render input through it
later. Bound to an input, it becomes a `fmt.Stringer` and `slog.LogValuer` that only
does the work when something actually prints it.

```sh
go get github.com/jannes-dailidow/go-lazystr
```

Requires Go 1.27.

```go
var tag = lazystr.New().TrimSpace().Upper().Wrap("[", "]")

tag.RenderString(" info ") // "[INFO]"
tag.Render(level)          // any fmt.Stringer

// rendered only if the debug line is actually written
slog.Debug("incoming", "req", lazystr.New().Truncate(80, "...").Bind(req))
```

More in `example_test.go`.

## Operations

- `Upper`, `Lower`
- `TrimSpace`, `Trim`, `TrimPrefix`, `TrimSuffix`
- `Prefix`, `Suffix`, `Wrap`, `Quote`
- `Replace`
- `Truncate`, `PadLeft`, `PadRight` (count runes, not bytes)
- `Repeat`, `Default`
- `Then` for anything else: `b.Then(strings.ToTitle)`, or another builder

`Truncate` and `Repeat` with `n <= 0` give `""` instead of panicking.

## Notes

`Builder` is a `func(string) string`. Every method wraps it in a new func and
returns that, so you can branch off a stored builder without the branches
affecting each other:

```go
base := lazystr.New().TrimSpace()
loud := base.Upper()
soft := base.Lower()
```

A nil `Builder` behaves like `New()`.

`Lazy` doesn't cache. Every `String()` reads the source again, so if the source
changes, the output does too.

Each step is one closure call. Fine for formatting and logging, not something to put
in a hot loop.

## Not done yet

- A fallible variant (`func(string) (string, error)`), like the X types in
  go-collections.
