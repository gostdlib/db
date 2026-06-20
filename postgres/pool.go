package postgres

import (
	"context"

	"github.com/gostdlib/db/safe"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool is a concurrency-safe pool of Postgres connections. Every method that runs
// SQL takes a safe.Query, so a raw string can never reach the server.
type Pool struct {
	raw *pgxpool.Pool
}

// newPoolConn wraps a pooled *pgxpool.Conn. Close returns it to the pool via
// Release, and the advanced API reaches the underlying *pgx.Conn via Conn.
func newPoolConn(c *pgxpool.Conn) *Conn {
	return &Conn{raw: c, pg: c.Conn(), release: c.Release}
}

// Exec acquires a connection and executes query, returning the resulting CommandTag.
func (p *Pool) Exec(ctx context.Context, query safe.Query, args ...any) (CommandTag, error) {
	return p.raw.Exec(ctx, query.String(), args...)
}

// Query acquires a connection and executes query, returning the resulting Rows.
// The connection is returned to the pool when Rows is closed.
func (p *Pool) Query(ctx context.Context, query safe.Query, args ...any) (Rows, error) {
	return p.raw.Query(ctx, query.String(), args...)
}

// QueryRow acquires a connection and executes query, which is expected to return
// at most one row. The connection is returned to the pool when Row's Scan is called.
func (p *Pool) QueryRow(ctx context.Context, query safe.Query, args ...any) Row {
	return p.raw.QueryRow(ctx, query.String(), args...)
}

// SendBatch acquires a connection and sends batch, returning the BatchResults.
func (p *Pool) SendBatch(ctx context.Context, batch *Batch) *BatchResults {
	return &BatchResults{raw: p.raw.SendBatch(ctx, &batch.raw)}
}

// CopyFrom acquires a connection and bulk-loads rows into tableName using the
// Postgres COPY protocol.
func (p *Pool) CopyFrom(ctx context.Context, tableName Identifier, columnNames []string, rowSrc CopyFromSource) (int64, error) {
	return p.raw.CopyFrom(ctx, tableName, columnNames, rowSrc)
}

// Begin acquires a connection and starts a transaction with the default options.
// The connection is returned to the pool when the transaction is committed or
// rolled back.
func (p *Pool) Begin(ctx context.Context) (*Tx, error) {
	tx, err := p.raw.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return &Tx{raw: tx}, nil
}

// BeginTx acquires a connection and starts a transaction with the given options.
func (p *Pool) BeginTx(ctx context.Context, opts TxOptions) (*Tx, error) {
	tx, err := p.raw.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &Tx{raw: tx}, nil
}

// Acquire takes a connection from the pool. The caller must Close it to return it
// to the pool.
func (p *Pool) Acquire(ctx context.Context) (*Conn, error) {
	c, err := p.raw.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	return newPoolConn(c), nil
}

// AcquireAllIdle takes all currently idle connections from the pool. The caller
// must Close each to return it to the pool.
func (p *Pool) AcquireAllIdle(ctx context.Context) []*Conn {
	raw := p.raw.AcquireAllIdle(ctx)
	conns := make([]*Conn, len(raw))
	for i, c := range raw {
		conns[i] = newPoolConn(c)
	}
	return conns
}

// AcquireFunc acquires a connection, calls fn with it, and returns it to the pool
// when fn returns.
func (p *Pool) AcquireFunc(ctx context.Context, fn func(*Conn) error) error {
	c, err := p.raw.Acquire(ctx)
	if err != nil {
		return err
	}
	defer c.Release()
	return fn(newPoolConn(c))
}

// Ping acquires a connection and verifies it is alive.
func (p *Pool) Ping(ctx context.Context) error {
	return p.raw.Ping(ctx)
}

// Reset closes all idle connections and marks all in-use connections to be closed
// when returned to the pool.
func (p *Pool) Reset() {
	p.raw.Reset()
}

// Stat returns a snapshot of the pool's statistics.
func (p *Pool) Stat() *Stat {
	return p.raw.Stat()
}

// Config returns a copy of the pool's configuration. PoolConfig is the pgx type and
// exposes raw pgx fields (such as the AfterConnect hook, which takes a *pgx.Conn),
// so reaching for it pulls pgx into view; it is an advanced escape hatch. For the
// pgx-free way to set the common knobs and hooks, use the PoolOption functions
// (WithMaxConns, WithAfterConnect, ...) with NewPool.
func (p *Pool) Config() *PoolConfig {
	return p.raw.Config()
}

// Close closes all connections in the pool and rejects future Acquire calls. It
// blocks until all acquired connections are returned.
func (p *Pool) Close() {
	p.raw.Close()
}
