package sqldb

import (
	"context"
	"database/sql"

	"github.com/gostdlib/db/safe"
)

// Tx is a database transaction wrapping a *sql.Tx. Every method that runs SQL takes
// a safe.Query. A transaction must end with Commit or Rollback.
type Tx struct {
	raw     *sql.Tx
	dialect Dialect
}

// Builder returns a Builder bound to this transaction's dialect.
func (t *Tx) Builder(options ...BuildOption) *Builder {
	return NewBuilder(t.dialect, options...)
}

// Exec executes query within the transaction without returning rows.
func (t *Tx) Exec(ctx context.Context, query safe.Query, args ...any) (Result, error) {
	return t.raw.ExecContext(ctx, query.String(), args...)
}

// Query executes query within the transaction and returns the resulting Rows.
func (t *Tx) Query(ctx context.Context, query safe.Query, args ...any) (*Rows, error) {
	return t.raw.QueryContext(ctx, query.String(), args...)
}

// QueryRow executes query within the transaction, which is expected to return at
// most one row.
func (t *Tx) QueryRow(ctx context.Context, query safe.Query, args ...any) *Row {
	return t.raw.QueryRowContext(ctx, query.String(), args...)
}

// Prepare creates a prepared statement for query, scoped to the transaction.
func (t *Tx) Prepare(ctx context.Context, query safe.Query) (*Stmt, error) {
	s, err := t.raw.PrepareContext(ctx, query.String())
	if err != nil {
		return nil, err
	}
	return &Stmt{raw: s}, nil
}

// Stmt returns a transaction-scoped version of stmt, which must have been prepared
// on the same DB.
func (t *Tx) Stmt(ctx context.Context, stmt *Stmt) *Stmt {
	return &Stmt{raw: t.raw.StmtContext(ctx, stmt.raw)}
}

// Commit commits the transaction.
func (t *Tx) Commit() error {
	return t.raw.Commit()
}

// Rollback aborts the transaction. It is safe to call after Commit; a finished
// transaction returns an error matching ErrTxDone.
func (t *Tx) Rollback() error {
	return t.raw.Rollback()
}
