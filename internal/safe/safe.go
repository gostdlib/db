package safe

// Query is a type that represents a query.
type Query struct {
	v    string
	safe bool
}

// String implements fmt.Stringer.
func (v Query) String() string {
	return v.v
}

// IsSafe reports whether the query should be considered safe to use in a database query
// without sanitization (for example, when the query may incorporate user input).
func (v Query) IsSafe() bool {
	return v.safe
}

// NewSafe is the internal raw mint of a trusted Query (IsSafe() == true) from an
// arbitrary string. It is kept in an internal package so that no code outside this
// module can forge a safe Query. It is called by package safe (its own NewSafe,
// which enforces a compile-time string constant) and by the build.Query builder,
// which only ever passes text assembled from trusted constants, escaped
// identifiers, and bound placeholders.
func NewSafe(s string) Query {
	return Query{v: s, safe: true}
}

// NewUnsafe creates a new Query from a string. Only use this if you are building a
// query from non-user input. Otherwise, use a query builder such as sqlitex.Builder
// to build a safe query that incorporates user input.
func NewUnsafe(s string) Query {
	return Query{v: s, safe: false}
}
