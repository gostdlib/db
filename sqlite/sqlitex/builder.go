// Copyright (c) 2024 The gostdlib Authors
//
// SPDX-License-Identifier: ISC

package sqlitex

import (
	"fmt"
	"strings"

	"github.com/gostdlib/db/internal/safe/build"
	"github.com/gostdlib/db/safe"
)

// trusted is satisfied only by string constants, so Builder.Add can append only
// compile-time-constant SQL, never a runtime string variable.
type trusted string

// Builder assembles a sanitized SQL query for SQLite. Developer-controlled SQL is
// added with Add (constant strings only). User-supplied values are bound as
// parameters with Value/Values and user-supplied identifiers are quote-escaped and
// screened against a deny list with Ident. Because nothing untrusted is ever
// inlined unescaped, the Query returned by Build reports IsSafe() == true.
//
// Build returns that Query together with the ordered bound arguments, ready for
// Execute:
//
//	b := sqlitex.NewBuilder()
//	b.Add("SELECT id FROM ").Ident(table).
//		Add(" WHERE name = ").Value(name).
//		Add(" ORDER BY ").Ident(sortCol).Add(" ").Keyword(dir, "ASC", "DESC")
//	q, args, err := b.Build()
//	if err != nil {
//		return err
//	}
//	err = sqlitex.Execute(conn, q, &sqlitex.ExecOptions{Args: args})
//
// Create a Builder with NewBuilder. A Builder is single-use and is not safe for
// concurrent use.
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

// NewBuilder returns a Builder. By default, identifiers are screened against
// build.DefaultDenyList; use options to change that. Because a Builder is returned
// directly (not paired with an error), an option that fails panics.
func NewBuilder(options ...BuildOption) *Builder {
	b := &Builder{deny: build.DefaultDenyList()}
	for _, o := range options {
		if err := o(b); err != nil {
			panic(err)
		}
	}
	b.a = build.New(sqliteDialect{}, b.deny)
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

// Ident appends name as a quote-escaped SQLite identifier after screening it
// against the deny list. Any error is reported by Build.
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

// In appends " IN (?, ?, ...)" for vs and binds each value. Calling In with no
// values is reported as an error by Build, because an empty "IN ()" list is not
// valid SQL.
func (b *Builder) In(vs ...any) *Builder {
	if len(vs) == 0 {
		b.a.SetErr(fmt.Errorf("sqlitex: In called with no values; an empty IN () list is not valid SQL"))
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

// sqliteDialect implements build.Dialect for SQLite.
type sqliteDialect struct{}

// QuoteIdent quotes a single SQLite identifier by wrapping it in double quotes and
// doubling any embedded double quote. An empty identifier or one containing a NUL
// byte is rejected. The whole input is treated as one identifier; schema-qualified
// names (such as main.users) must be added as separate Ident calls.
func (sqliteDialect) QuoteIdent(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("identifier is empty")
	}
	if strings.IndexByte(raw, 0) >= 0 {
		return "", fmt.Errorf("identifier contains a NUL byte")
	}
	return `"` + strings.ReplaceAll(raw, `"`, `""`) + `"`, nil
}

// Placeholder returns "?"; SQLite numbers anonymous parameters in order of
// appearance, which matches the order arguments are bound.
func (sqliteDialect) Placeholder(n int) string {
	return "?"
}
