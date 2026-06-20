package sqldb

import (
	"context"
	"database/sql"
)

// Stmt is a prepared statement wrapping a *sql.Stmt. It is safe by construction:
// the SQL was fixed when it was prepared (from a safe.Query), so its execution
// methods take only arguments and never a query string.
type Stmt struct {
	raw *sql.Stmt
}

// Exec executes the prepared statement with the given arguments.
func (s *Stmt) Exec(ctx context.Context, args ...any) (Result, error) {
	return s.raw.ExecContext(ctx, args...)
}

// Query executes the prepared statement and returns the resulting Rows.
func (s *Stmt) Query(ctx context.Context, args ...any) (*Rows, error) {
	return s.raw.QueryContext(ctx, args...)
}

// QueryRow executes the prepared statement, which is expected to return at most one
// row.
func (s *Stmt) QueryRow(ctx context.Context, args ...any) *Row {
	return s.raw.QueryRowContext(ctx, args...)
}

// Close releases the prepared statement.
func (s *Stmt) Close() error {
	return s.raw.Close()
}
