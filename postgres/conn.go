package postgres

import (
	"context"

	"github.com/gostdlib/db/postgres/pgtype"
	"github.com/gostdlib/db/safe"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// sqlConn is the set of SQL-executing methods shared by *pgx.Conn (a direct
// connection) and *pgxpool.Conn (a pooled connection). Conn wraps one of these so
// a single type serves both, requiring safe.Query at every SQL entry point.
type sqlConn interface {
	Exec(ctx context.Context, sql string, arguments ...any) (CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
	CopyFrom(ctx context.Context, tableName Identifier, columnNames []string, rowSrc CopyFromSource) (int64, error)
	Begin(ctx context.Context) (pgx.Tx, error)
	BeginTx(ctx context.Context, txOptions TxOptions) (pgx.Tx, error)
	Ping(ctx context.Context) error
}

// Both connection kinds must satisfy sqlConn; assert it at compile time so a pgx
// signature change fails here rather than obscurely at a call site.
var (
	_ sqlConn = (*pgx.Conn)(nil)
	_ sqlConn = (*pgxpool.Conn)(nil)
)

// Conn is a single Postgres connection. It wraps either a direct connection (from
// Connect) or a pooled connection (from Pool.Acquire). Every method that runs SQL
// takes a safe.Query, so a raw string can never reach the server.
type Conn struct {
	raw     sqlConn   // shared SQL methods; *pgx.Conn or *pgxpool.Conn
	pg      *pgx.Conn // underlying connection for the advanced API (TypeMap, Prepare, ...)
	release func()    // returns the connection to its Pool; nil for a direct connection
}

// newConn wraps a direct *pgx.Conn.
func newConn(c *pgx.Conn) *Conn {
	return &Conn{raw: c, pg: c}
}

// Exec executes query and returns the resulting CommandTag.
func (c *Conn) Exec(ctx context.Context, query safe.Query, args ...any) (CommandTag, error) {
	return c.raw.Exec(ctx, query.String(), args...)
}

// Query executes query and returns the resulting Rows.
func (c *Conn) Query(ctx context.Context, query safe.Query, args ...any) (Rows, error) {
	return c.raw.Query(ctx, query.String(), args...)
}

// QueryRow executes query, which is expected to return at most one row, and
// returns a Row whose Scan reads it.
func (c *Conn) QueryRow(ctx context.Context, query safe.Query, args ...any) Row {
	return c.raw.QueryRow(ctx, query.String(), args...)
}

// SendBatch sends batch and returns the BatchResults.
func (c *Conn) SendBatch(ctx context.Context, batch *Batch) *BatchResults {
	return &BatchResults{raw: c.raw.SendBatch(ctx, &batch.raw)}
}

// CopyFrom bulk-loads rows into tableName using the Postgres COPY protocol.
func (c *Conn) CopyFrom(ctx context.Context, tableName Identifier, columnNames []string, rowSrc CopyFromSource) (int64, error) {
	return c.raw.CopyFrom(ctx, tableName, columnNames, rowSrc)
}

// Begin starts a transaction with the default options.
func (c *Conn) Begin(ctx context.Context) (*Tx, error) {
	tx, err := c.raw.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return &Tx{raw: tx}, nil
}

// BeginTx starts a transaction with the given options.
func (c *Conn) BeginTx(ctx context.Context, opts TxOptions) (*Tx, error) {
	tx, err := c.raw.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &Tx{raw: tx}, nil
}

// Prepare creates a prepared statement named name for query. Reusing name with a
// different query is an error.
func (c *Conn) Prepare(ctx context.Context, name string, query safe.Query) (*StatementDescription, error) {
	return c.pg.Prepare(ctx, name, query.String())
}

// Deallocate releases the prepared statement named name.
func (c *Conn) Deallocate(ctx context.Context, name string) error {
	return c.pg.Deallocate(ctx, name)
}

// DeallocateAll releases all prepared statements on the connection.
func (c *Conn) DeallocateAll(ctx context.Context) error {
	return c.pg.DeallocateAll(ctx)
}

// WaitForNotification blocks until a LISTEN/NOTIFY notification is received or ctx
// is done.
func (c *Conn) WaitForNotification(ctx context.Context) (*Notification, error) {
	return c.pg.WaitForNotification(ctx)
}

// TypeMap returns the connection's type map. Register custom Postgres types on it
// (for example, conn.TypeMap().RegisterType(...)) without importing pgx.
func (c *Conn) TypeMap() *pgtype.Map {
	return c.pg.TypeMap()
}

// LoadType queries the server for the type named typeName and returns it, ready to
// register on a TypeMap.
func (c *Conn) LoadType(ctx context.Context, typeName string) (*pgtype.Type, error) {
	return c.pg.LoadType(ctx, typeName)
}

// LoadTypes queries the server for the named types and returns them in dependency
// order, ready to register on a TypeMap.
func (c *Conn) LoadTypes(ctx context.Context, typeNames []string) ([]*pgtype.Type, error) {
	return c.pg.LoadTypes(ctx, typeNames)
}

// Config returns a copy of the connection's configuration. ConnConfig is the pgx
// type and exposes raw pgx fields, so it is an advanced escape hatch rather than
// part of the pgx-free surface.
func (c *Conn) Config() *ConnConfig {
	return c.pg.Config()
}

// Ping verifies the connection is alive by executing an empty query.
func (c *Conn) Ping(ctx context.Context) error {
	return c.raw.Ping(ctx)
}

// IsClosed reports whether the connection is closed.
func (c *Conn) IsClosed() bool {
	return c.pg.IsClosed()
}

// Close releases the connection. For a pooled connection (from Pool.Acquire) it
// returns the connection to the pool and ignores ctx; for a direct connection
// (from Connect) it closes the underlying connection.
func (c *Conn) Close(ctx context.Context) error {
	if c.release != nil {
		c.release()
		return nil
	}
	return c.pg.Close(ctx)
}
