package sqldb

import (
	"fmt"

	"github.com/gostdlib/db/internal/safe/build"
	"github.com/gostdlib/db/safe"
)

// trusted is satisfied only by string constants, so Builder.Add can append only
// compile-time-constant SQL, never a runtime string variable.
type trusted string

// Builder assembles a sanitized SQL query for a specific Dialect. Developer-
// controlled SQL is added with Add (constant strings only). User-supplied values
// are bound as parameters with Value/Values and user-supplied identifiers are
// quote-escaped and screened against a deny list with Ident. Because nothing
// untrusted is ever inlined unescaped, the Query returned by Build reports
// IsSafe() == true.
//
// Obtain a Builder already bound to a connection's dialect with DB.Builder,
// Conn.Builder, or Tx.Builder; the placeholder and identifier syntax then match
// that database automatically. NewBuilder creates a standalone Builder for a given
// Dialect. A Builder is single-use and is not safe for concurrent use.
type Builder struct {
	a    *build.Query
	deny build.DenyList
}

// BuildOption configures a Builder. Options are applied in order, so a later option
// overrides an earlier one.
type BuildOption func(*Builder) error

// WithDenyList replaces the default identifier deny list. tokens are rejected as
// case-insensitive substrings (such as ";" or "--") and keywords are rejected when
// an identifier equals one exactly (case-insensitively, such as "DROP"). Either may
// be nil.
func WithDenyList(tokens, keywords []string) BuildOption {
	return func(b *Builder) error {
		b.deny = build.NewDenyList(tokens, keywords)
		return nil
	}
}

// WithoutDenyList disables identifier deny-list screening, relying solely on
// quote-escaping to neutralize identifiers. Bound values are unaffected; they are
// always bound regardless. NUL bytes in identifiers are still rejected.
func WithoutDenyList() BuildOption {
	return func(b *Builder) error {
		b.deny = build.DenyList{}
		return nil
	}
}

// NewBuilder returns a Builder that emits SQL for d. By default, identifiers are
// screened against build.DefaultDenyList; use options to change that. Because a
// Builder is returned directly (not paired with an error), an option that fails
// panics.
func NewBuilder(d Dialect, options ...BuildOption) *Builder {
	b := &Builder{deny: build.DefaultDenyList()}
	for _, o := range options {
		if err := o(b); err != nil {
			panic(err)
		}
	}
	b.a = build.New(d, b.deny)
	return b
}

// Add appends trusted, constant SQL verbatim. The parameter type accepts only
// string constants, so a runtime string cannot be passed:
//
//	b.Add("SELECT * FROM users")     // compiles
//	b.Add("ORDER BY " + dir)         // compile error: dir is not constant
func (b *Builder) Add(sql trusted) *Builder {
	b.a.Trusted(string(sql))
	return b
}

// Ident appends name as a quote-escaped identifier (using the Builder's dialect)
// after screening it against the deny list. Any error is reported by Build.
func (b *Builder) Ident(name string) *Builder {
	b.a.Ident(name)
	return b
}

// Value appends a bind placeholder for v and binds v as an argument. v is never
// inlined into the SQL text.
func (b *Builder) Value(v any) *Builder {
	b.a.Value(v)
	return b
}

// Values appends a comma-separated list of bind placeholders for vs and binds each
// value.
func (b *Builder) Values(vs ...any) *Builder {
	b.a.Values(vs...)
	return b
}

// In appends " IN (?, ?, ...)" (with the dialect's placeholders) for vs and binds
// each value. Calling In with no values is reported as an error by Build, because
// an empty "IN ()" list is not valid SQL.
func (b *Builder) In(vs ...any) *Builder {
	if len(vs) == 0 {
		b.a.SetErr(fmt.Errorf("sqldb: In called with no values; an empty IN () list is not valid SQL"))
		return b
	}
	b.a.Trusted(" IN (")
	b.a.Values(vs...)
	b.a.Trusted(")")
	return b
}

// Keyword appends the entry of allowed that matches value case-insensitively. It
// is the safe way to inline a user-chosen structural keyword such as ASC or DESC:
// the appended text is always one of the trusted constants in allowed, never value
// itself. allowed accepts only string constants. If value matches no entry, the
// error is reported by Build.
func (b *Builder) Keyword(value string, allowed ...trusted) *Builder {
	strs := make([]string, len(allowed))
	for i, a := range allowed {
		strs[i] = string(a)
	}
	b.a.Keyword(value, strs...)
	return b
}

// Build returns the assembled safe.Query and its ordered bound arguments. If any
// step failed (a rejected identifier, an unmatched keyword), Build returns that
// error and a zero Query.
func (b *Builder) Build() (safe.Query, []any, error) {
	return b.a.Build()
}
