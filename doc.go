// Package lazystr chains string operations into a [Builder] that can be stored and
// rendered later.
//
// A Builder has no input of its own. [Builder.Render] and [Builder.RenderString] run
// an input through it right away. [Builder.Bind] and [Builder.BindString] return a
// [Lazy] instead, which renders on String or LogValue, so a Lazy passed to a log call
// that gets filtered out costs nothing but the Bind.
//
// Builder is a func type and every method returns a new one, so a stored Builder can
// be branched without the branches seeing each other:
//
//	base := lazystr.New().TrimSpace()
//	loud := base.Upper()
//	soft := base.Lower()
//
// The nil Builder is the identity. Operations that count, like [Builder.Truncate] and
// [Builder.PadLeft], count runes.
package lazystr
