package postgresx

import "github.com/gostdlib/db/sqldb"

// pgDialect is the Postgres dialect: $1, $2, ... placeholders and double-quoted
// identifiers. It reuses the generic dialect primitives from sqldb so the builder
// implementation lives in exactly one place.
var pgDialect = sqldb.NewDialect(sqldb.DollarN, sqldb.DoubleQuoteIdent)

// Builder assembles a sanitized SQL query for Postgres. It is the generic
// [sqldb.Builder] bound to the Postgres dialect; see that type for the full method
// set: Add (constant SQL only), Value/Values/In (bound parameters), Ident
// (quote-escaped, deny-list-screened identifiers), Keyword (whitelisted keywords),
// and Build. Because nothing untrusted is ever inlined unescaped, the Query
// returned by Build reports IsSafe() == true.
//
// Placeholders render as $1, $2, ... in the order Value/Values are called:
//
//	b := postgresx.NewBuilder()
//	b.Add("SELECT id FROM ").Ident(table).
//		Add(" WHERE name = ").Value(name).
//		Add(" ORDER BY ").Ident(sortCol).Add(" ").Keyword(dir, "ASC", "DESC")
//	q, args, err := b.Build()
//	if err != nil {
//		return err
//	}
//	rows, err := pool.Query(ctx, q, args...)
//
// A Builder is single-use and is not safe for concurrent use.
type Builder = sqldb.Builder

// BuildOption configures a Builder. See [WithDenyList] and [WithoutDenyList].
type BuildOption = sqldb.BuildOption

// WithDenyList replaces the default identifier deny list. See [sqldb.WithDenyList].
func WithDenyList(tokens, keywords []string) BuildOption {
	return sqldb.WithDenyList(tokens, keywords)
}

// WithoutDenyList disables identifier deny-list screening, relying solely on
// quote-escaping. See [sqldb.WithoutDenyList].
func WithoutDenyList() BuildOption {
	return sqldb.WithoutDenyList()
}

// NewBuilder returns a Builder that emits Postgres SQL ($1, $2, ... placeholders,
// double-quoted identifiers). By default, identifiers are screened against the
// standard deny list; use options to change that. An option that fails panics.
func NewBuilder(options ...BuildOption) *Builder {
	return sqldb.NewBuilder(pgDialect, options...)
}
