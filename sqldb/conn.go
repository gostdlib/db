package sqldb

import (
	"context"
	"database/sql"

	"github.com/gostdlib/db/safe"
)

// Conn is a single database connection wrapping a *sql.Conn, taken from a DB with
// Conn. Every method that runs SQL takes a safe.Query. The caller must Close it to
// return it to the pool.
type Conn struct {
	raw     *sql.Conn
	dialect Dialect
}

// Builder returns a Builder bound to this connection's dialect.
func (c *Conn) Builder(options ...BuildOption) *Builder {
	return NewBuilder(c.dialect, options...)
}

// Exec executes query without returning rows.
func (c *Conn) Exec(ctx context.Context, query safe.Query, args ...any) (Result, error) {
	return c.raw.ExecContext(ctx, query.String(), args...)
}

// Query executes query and returns the resulting Rows.
func (c *Conn) Query(ctx context.Context, query safe.Query, args ...any) (*Rows, error) {
	return c.raw.QueryContext(ctx, query.String(), args...)
}

// QueryRow executes query, which is expected to return at most one row.
func (c *Conn) QueryRow(ctx context.Context, query safe.Query, args ...any) *Row {
	return c.raw.QueryRowContext(ctx, query.String(), args...)
}

// Prepare creates a prepared statement for query, scoped to this connection.
func (c *Conn) Prepare(ctx context.Context, query safe.Query) (*Stmt, error) {
	s, err := c.raw.PrepareContext(ctx, query.String())
	if err != nil {
		return nil, err
	}
	return &Stmt{raw: s}, nil
}

// Begin starts a transaction on this connection with the default isolation level.
func (c *Conn) Begin(ctx context.Context) (*Tx, error) {
	return c.BeginTx(ctx, nil)
}

// BeginTx starts a transaction on this connection. A nil opts uses the default
// isolation level and read-write mode.
func (c *Conn) BeginTx(ctx context.Context, opts *TxOptions) (*Tx, error) {
	tx, err := c.raw.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &Tx{raw: tx, dialect: c.dialect}, nil
}

// Ping verifies the connection is alive.
func (c *Conn) Ping(ctx context.Context) error {
	return c.raw.PingContext(ctx)
}

// Close returns the connection to the pool.
func (c *Conn) Close() error {
	return c.raw.Close()
}
