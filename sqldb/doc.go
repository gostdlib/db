// Package sqldb is a safe, generic wrapper around the standard library
// database/sql. Every method that runs SQL takes a [safe.Query] instead of a
// string, so a raw, possibly attacker-influenced string can never reach the server:
// a query must come from a compile-time constant ([safe.NewSafe]), an explicitly
// audited string ([safe.NewUnsafe]), or a [Builder] that binds values and escapes
// identifiers.
//
// sqldb holds the mechanics that are identical for every database/sql driver — the
// DB, Conn, Tx, and Stmt wrappers, the result-type aliases, and the query Builder.
// What differs per database is supplied as a [Dialect] (placeholder and identifier
// syntax). Thin adapter packages — for example, github.com/gostdlib/db/mysql —
// register their driver, provide their Dialect and DSN/config type, and expose a
// friendly constructor, so callers never import the underlying driver.
//
// Databases with a rich native Go API worth wrapping directly (PostgreSQL via pgx
// in github.com/gostdlib/db/postgres, SQLite via github.com/gostdlib/db/sqlite) have
// their own packages instead; sqldb is for drivers that are used through
// database/sql.
//
// # Dialect-aware Builder
//
// A DB, Conn, or Tx carries its Dialect, so Builder returns a Builder already
// configured for that database — no need to pick a placeholder style:
//
//	b := db.Builder()
//	b.Add("SELECT id FROM ").Ident(table).Add(" WHERE name = ").Value(name)
//	q, args, err := b.Build()
//	if err != nil {
//		// handle
//	}
//	rows, err := db.Query(ctx, q, args...)
package sqldb
