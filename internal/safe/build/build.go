package build

import (
	"fmt"
	"slices"
	"strings"

	safe "github.com/gostdlib/db/internal/safe"
)

// Dialect supplies the database-specific rules a Query builder needs to turn raw
// identifiers and bound values into safe SQL text. Each database package (for
// example, github.com/gostdlib/db/sqlite/sqlitex) provides its own Dialect.
type Dialect interface {
	// QuoteIdent escapes raw so that any content becomes a single, inert SQL
	// identifier (for example, SQLite turns ev"il into "ev""il"). It returns an
	// error if raw cannot be represented as a safe identifier.
	QuoteIdent(raw string) (string, error)
	// Placeholder returns the bind-parameter token for the n-th bound value, where
	// n is 1-based (SQLite returns "?"; PostgreSQL returns "$1", "$2", ...).
	Placeholder(n int) string
}

// DenyList rejects dangerous tokens and keywords found in untrusted text that is
// inlined into a query (such as an identifier). It is a defense-in-depth control:
// identifiers are always escaped by the Dialect and values are always bound, so
// the deny list exists to catch mistakes, not as the primary defense. A NUL byte
// is always rejected, regardless of configuration.
//
// The zero value rejects only NUL bytes. Use DefaultDenyList for the standard set
// or NewDenyList to build a custom one.
type DenyList struct {
	tokens   []string        // rejected as substrings, case-insensitively (";", "--")
	keywords map[string]bool // rejected when the whole identifier equals one, upper-cased ("DROP", "UNION")
}

// DefaultDenyList returns the standard DenyList: it rejects the statement-break
// and comment tokens ";", "--", "/*", "*/" and the keywords DROP, DELETE,
// TRUNCATE, ALTER, ATTACH, DETACH, PRAGMA, UNION, EXEC, VACUUM, and REINDEX.
func DefaultDenyList() DenyList {
	tokens := []string{";", "--", "/*", "*/"}
	keywords := []string{"DROP", "DELETE", "TRUNCATE", "ALTER", "ATTACH", "DETACH", "PRAGMA", "UNION", "EXEC", "VACUUM", "REINDEX"}
	return NewDenyList(tokens, keywords)
}

// NewDenyList returns a DenyList that rejects the given tokens (matched as
// case-insensitive substrings) and keywords (rejected when the whole identifier
// equals the keyword, case-insensitively). Either may be nil. The tokens slice is
// copied, so a later mutation by the caller does not affect the DenyList.
func NewDenyList(tokens []string, keywords []string) DenyList {
	d := DenyList{tokens: slices.Clone(tokens)}
	if len(keywords) > 0 {
		d.keywords = make(map[string]bool, len(keywords))
		for _, k := range keywords {
			d.keywords[strings.ToUpper(k)] = true
		}
	}
	return d
}

// check reports an error if raw contains a NUL byte or a denied token, or if raw
// is exactly a denied keyword. Keywords are matched against the whole identifier so
// that ordinary names whose segments happen to be keywords (such as "union_id") are
// allowed — a quoted identifier is inert regardless, so the keyword list only guards
// against an identifier that is literally a bare SQL keyword.
func (d DenyList) check(raw string) error {
	if strings.IndexByte(raw, 0) >= 0 {
		return fmt.Errorf("contains a NUL byte")
	}
	upper := strings.ToUpper(raw)
	for _, t := range d.tokens {
		if strings.Contains(upper, strings.ToUpper(t)) {
			return fmt.Errorf("contains disallowed token %q", t)
		}
	}
	if d.keywords[upper] {
		return fmt.Errorf("is the disallowed keyword %q", raw)
	}
	return nil
}

// Query is a builder that assembles a safe.Query from trusted constant SQL,
// escaped identifiers, and bound-parameter placeholders. It is database-agnostic;
// a Dialect supplies the quoting and placeholder syntax. Database packages wrap a
// Query to expose a fluent, constant-enforcing builder (see sqlitex.Builder).
//
// Because every part a Query accepts is either trusted constant SQL, a
// Dialect-escaped identifier, or a bound placeholder, the safe.Query returned by
// Build reports IsSafe() == true.
//
// The zero value is not usable; create one with New. A Query is single-use and is
// not safe for concurrent use.
type Query struct {
	dialect Dialect
	deny    DenyList
	buf     strings.Builder
	args    []any
	err     error
}

// New returns a Query that uses d for quoting and placeholders and deny to screen
// inlined identifiers.
func New(d Dialect, deny DenyList) *Query {
	return &Query{dialect: d, deny: deny}
}

// Trusted appends s verbatim. Callers must pass only developer-controlled,
// compile-time-constant SQL; wrapping builders enforce this at compile time.
func (b *Query) Trusted(s string) {
	if b.err != nil {
		return
	}
	b.buf.WriteString(s)
}

// Ident screens name against the deny list, quote-escapes it with the Dialect,
// and appends the result. The first error encountered is reported by Build.
func (b *Query) Ident(name string) {
	if b.err != nil {
		return
	}
	if err := b.deny.check(name); err != nil {
		b.err = fmt.Errorf("safe: identifier %q rejected: %w", name, err)
		return
	}
	quoted, err := b.dialect.QuoteIdent(name)
	if err != nil {
		b.err = fmt.Errorf("safe: identifier %q: %w", name, err)
		return
	}
	b.buf.WriteString(quoted)
}

// Value appends a bind placeholder for v and records v as a bound argument. The
// value is never inlined into the SQL text, so it needs no escaping or screening.
func (b *Query) Value(v any) {
	if b.err != nil {
		return
	}
	b.args = append(b.args, v)
	b.buf.WriteString(b.dialect.Placeholder(len(b.args)))
}

// Values appends a comma-separated list of bind placeholders for vs (for use in an
// IN clause) and records each as a bound argument.
func (b *Query) Values(vs ...any) {
	if b.err != nil {
		return
	}
	for i, v := range vs {
		if i > 0 {
			b.buf.WriteString(", ")
		}
		b.args = append(b.args, v)
		b.buf.WriteString(b.dialect.Placeholder(len(b.args)))
	}
}

// Keyword appends the first entry of allowed that equals value case-insensitively.
// It is the safe way to inline a user-chosen structural keyword such as ASC or
// DESC: the appended text is always one of the trusted constants in allowed, never
// value itself. If value matches no entry, the error is reported by Build.
func (b *Query) Keyword(value string, allowed ...string) {
	if b.err != nil {
		return
	}
	for _, k := range allowed {
		if strings.EqualFold(value, k) {
			b.buf.WriteString(k)
			return
		}
	}
	b.err = fmt.Errorf("safe: keyword %q is not one of %v", value, allowed)
}

// SetErr records err as the builder's error if no earlier error exists. It lets a
// wrapping builder report a construction problem (such as an empty IN list) through
// the same Build error path. A nil err is ignored.
func (b *Query) SetErr(err error) {
	if b.err != nil || err == nil {
		return
	}
	b.err = err
}

// Build returns the assembled safe.Query and its bound arguments, or the first
// error encountered while building. The returned args are a copy, so the caller may
// retain or append to them without aliasing builder state.
func (b *Query) Build() (safe.Query, []any, error) {
	if b.err != nil {
		return safe.Query{}, nil, b.err
	}
	return safe.NewSafe(b.buf.String()), slices.Clone(b.args), nil
}
