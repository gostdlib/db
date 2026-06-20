package sqldb

import (
	"context"
	"database/sql"
	"time"

	"github.com/gostdlib/db/safe"
)

// DB is a pool of database connections wrapping a *sql.DB. Every method that runs
// SQL takes a safe.Query, so a raw string can never reach the server. A DB carries
// its Dialect, so Builder hands back a Builder already configured for this database.
//
// DB is safe for concurrent use.
type DB struct {
	raw     *sql.DB
	dialect Dialect
}

// Builder returns a Builder bound to this database's dialect (placeholders and
// identifier quoting). Pass options to adjust the identifier deny list.
func (db *DB) Builder(options ...BuildOption) *Builder {
	return NewBuilder(db.dialect, options...)
}

// Exec executes query without returning rows.
func (db *DB) Exec(ctx context.Context, query safe.Query, args ...any) (Result, error) {
	return db.raw.ExecContext(ctx, query.String(), args...)
}

// Query executes query and returns the resulting Rows.
func (db *DB) Query(ctx context.Context, query safe.Query, args ...any) (*Rows, error) {
	return db.raw.QueryContext(ctx, query.String(), args...)
}

// QueryRow executes query, which is expected to return at most one row, and returns
// a Row whose Scan reads it.
func (db *DB) QueryRow(ctx context.Context, query safe.Query, args ...any) *Row {
	return db.raw.QueryRowContext(ctx, query.String(), args...)
}

// Prepare creates a prepared statement for query. The returned Stmt is safe by
// construction: its SQL is fixed, so its execution methods take only arguments.
func (db *DB) Prepare(ctx context.Context, query safe.Query) (*Stmt, error) {
	s, err := db.raw.PrepareContext(ctx, query.String())
	if err != nil {
		return nil, err
	}
	return &Stmt{raw: s}, nil
}

// Begin starts a transaction with the default isolation level.
func (db *DB) Begin(ctx context.Context) (*Tx, error) {
	return db.BeginTx(ctx, nil)
}

// BeginTx starts a transaction with the given options. A nil opts uses the default
// isolation level and read-write mode.
func (db *DB) BeginTx(ctx context.Context, opts *TxOptions) (*Tx, error) {
	tx, err := db.raw.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &Tx{raw: tx, dialect: db.dialect}, nil
}

// Conn takes a single connection from the pool. The caller must Close it to return
// it to the pool.
func (db *DB) Conn(ctx context.Context) (*Conn, error) {
	c, err := db.raw.Conn(ctx)
	if err != nil {
		return nil, err
	}
	return &Conn{raw: c, dialect: db.dialect}, nil
}

// Ping verifies a connection to the database is alive, establishing one if needed.
func (db *DB) Ping(ctx context.Context) error {
	return db.raw.PingContext(ctx)
}

// SetMaxOpenConns sets the maximum number of open connections. A value <= 0 means
// unlimited.
func (db *DB) SetMaxOpenConns(n int) { db.raw.SetMaxOpenConns(n) }

// SetMaxIdleConns sets the maximum number of idle connections.
func (db *DB) SetMaxIdleConns(n int) { db.raw.SetMaxIdleConns(n) }

// SetConnMaxLifetime sets the maximum time a connection may be reused. A value <= 0
// means connections are not closed due to age.
func (db *DB) SetConnMaxLifetime(d time.Duration) { db.raw.SetConnMaxLifetime(d) }

// SetConnMaxIdleTime sets the maximum time a connection may be idle. A value <= 0
// means connections are not closed due to idle time.
func (db *DB) SetConnMaxIdleTime(d time.Duration) { db.raw.SetConnMaxIdleTime(d) }

// Stats returns a snapshot of the pool's statistics.
func (db *DB) Stats() DBStats { return db.raw.Stats() }

// Close closes the pool and all its connections.
func (db *DB) Close() error { return db.raw.Close() }
