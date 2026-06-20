package postgres

import (
	"context"

	"github.com/gostdlib/db/safe"
	"github.com/jackc/pgx/v5"
)

// Tx is a Postgres transaction. Begin starts a pseudo-nested transaction
// (savepoint). Every method that runs SQL takes a safe.Query, so a raw string can
// never reach the server.
//
// A deferred Rollback is safe even after a successful Commit: once the
// transaction is closed, Rollback is a no-op that returns an error matching
// ErrTxClosed.
type Tx struct {
	raw pgx.Tx
}

// Exec executes query within the transaction and returns the resulting CommandTag.
func (t *Tx) Exec(ctx context.Context, query safe.Query, args ...any) (CommandTag, error) {
	return t.raw.Exec(ctx, query.String(), args...)
}

// Query executes query within the transaction and returns the resulting Rows.
func (t *Tx) Query(ctx context.Context, query safe.Query, args ...any) (Rows, error) {
	return t.raw.Query(ctx, query.String(), args...)
}

// QueryRow executes query within the transaction, which is expected to return at
// most one row, and returns a Row whose Scan reads it.
func (t *Tx) QueryRow(ctx context.Context, query safe.Query, args ...any) Row {
	return t.raw.QueryRow(ctx, query.String(), args...)
}

// SendBatch sends batch within the transaction and returns the BatchResults.
func (t *Tx) SendBatch(ctx context.Context, batch *Batch) *BatchResults {
	return &BatchResults{raw: t.raw.SendBatch(ctx, &batch.raw)}
}

// CopyFrom bulk-loads rows into tableName within the transaction using the
// Postgres COPY protocol.
func (t *Tx) CopyFrom(ctx context.Context, tableName Identifier, columnNames []string, rowSrc CopyFromSource) (int64, error) {
	return t.raw.CopyFrom(ctx, tableName, columnNames, rowSrc)
}

// Prepare creates a prepared statement named name for query, scoped to the
// transaction.
func (t *Tx) Prepare(ctx context.Context, name string, query safe.Query) (*StatementDescription, error) {
	return t.raw.Prepare(ctx, name, query.String())
}

// Begin starts a pseudo-nested transaction implemented with a savepoint.
func (t *Tx) Begin(ctx context.Context) (*Tx, error) {
	tx, err := t.raw.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return &Tx{raw: tx}, nil
}

// Commit commits the transaction, or releases the savepoint for a pseudo-nested
// transaction.
func (t *Tx) Commit(ctx context.Context) error {
	return t.raw.Commit(ctx)
}

// Rollback rolls back the transaction, or rolls back to the savepoint for a
// pseudo-nested transaction.
func (t *Tx) Rollback(ctx context.Context) error {
	return t.raw.Rollback(ctx)
}

// LargeObjects returns the API for working with Postgres large objects within the
// transaction.
func (t *Tx) LargeObjects() LargeObjects {
	return t.raw.LargeObjects()
}

// Conn returns the Conn on which the transaction is executing.
func (t *Tx) Conn() *Conn {
	return newConn(t.raw.Conn())
}
