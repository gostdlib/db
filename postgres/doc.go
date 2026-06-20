// Package postgres is a safe wrapper around github.com/jackc/pgx/v5. Every method
// that runs SQL takes a [safe.Query] instead of a string, so a raw, possibly
// attacker-influenced string can never reach the server: a query must be built
// from a compile-time constant ([safe.NewSafe]), an explicitly audited string
// ([safe.NewUnsafe]), or a [postgresx.Builder] that binds values and escapes
// identifiers.
//
// The package also hides pgx entirely. Callers import only this package and its
// subpackages — github.com/gostdlib/db/postgres/postgresx for the query Builder
// and transaction helpers, and github.com/gostdlib/db/postgres/pgtype for
// Postgres-specific scan types — and never import pgx directly. Result and data
// types (Rows, Row, CommandTag, Notification, PgError, ...) are re-exported here;
// the row-collection helpers (CollectRows, RowToStructByName, ...) are too.
//
// # Connecting
//
// Use [NewPool] for most applications, or [Connect] for a single connection:
//
//	pool, err := postgres.NewPool(ctx, dsn, postgres.WithMaxConns(10))
//	if err != nil {
//		// handle
//	}
//	defer pool.Close()
//
// # Running queries
//
// Pool, Conn, and Tx all expose Exec, Query, and QueryRow taking a safe.Query:
//
//	rows, err := pool.Query(ctx, safe.NewSafe("SELECT id, name FROM users WHERE active = $1"), true)
//
// For dynamic SQL, use a [postgresx.Builder] so identifiers are escaped and values
// are bound as $1, $2, ... parameters.
//
// # Custom types
//
// Register Postgres-specific types on a connection's type map without importing
// pgx, using the re-exported pgtype package and [Conn.TypeMap]. For a pool, do it
// once per connection with [WithAfterConnect].
//
// # LISTEN/NOTIFY
//
// Issue LISTEN and NOTIFY through Exec with a safe.Query, then block for delivery
// with [Conn.WaitForNotification], which returns a re-exported [Notification].
package postgres
