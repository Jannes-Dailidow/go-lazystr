package lazystr

// Default replaces an empty string with fallback. Only "" counts as empty, so chain
// it after [Builder.TrimSpace] to treat blank input the same way.
func (b Builder) Default(fallback string) Builder {
	return b.Then(func(s string) string {
		if s == "" {
			return fallback
		}
		return s
	})
}
