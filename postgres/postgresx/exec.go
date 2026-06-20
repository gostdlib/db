package postgresx

import (
	"context"
	"errors"

	"github.com/gostdlib/db/postgres"
	"github.com/gostdlib/db/safe"
)

// Beginner starts a transaction with the default options. It is satisfied by
// *postgres.Pool, *postgres.Conn, and *postgres.Tx (which begins a savepoint).
type Beginner interface {
	Begin(ctx context.Context) (*postgres.Tx, error)
}

// TxBeginner starts a transaction with explicit options. It is satisfied by
// *postgres.Pool and *postgres.Conn.
type TxBeginner interface {
	BeginTx(ctx context.Context, opts postgres.TxOptions) (*postgres.Tx, error)
}

// Execer runs a query that returns a CommandTag. It is satisfied by *postgres.Pool,
// *postgres.Conn, and *postgres.Tx.
type Execer interface {
	Exec(ctx context.Context, query safe.Query, args ...any) (postgres.CommandTag, error)
}

// Querier runs a query that returns Rows. It is satisfied by *postgres.Pool,
// *postgres.Conn, and *postgres.Tx.
type Querier interface {
	Query(ctx context.Context, query safe.Query, args ...any) (postgres.Rows, error)
}

// InTx runs fn inside a transaction begun on db. It commits if fn returns nil and
// rolls back otherwise. If fn panics, the transaction is rolled back and the panic
// re-raised.
func InTx(ctx context.Context, db Beginner, fn func(*postgres.Tx) error) (err error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	return runTx(ctx, tx, fn)
}

// InTxOptions runs fn inside a transaction begun on db with opts. It commits if fn
// returns nil and rolls back otherwise.
func InTxOptions(ctx context.Context, db TxBeginner, opts postgres.TxOptions, fn func(*postgres.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	return runTx(ctx, tx, fn)
}

// runTx executes fn against tx and commits or rolls back. A panic in fn triggers a
// rollback and is re-raised.
func runTx(ctx context.Context, tx *postgres.Tx, fn func(*postgres.Tx) error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
		if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				err = errors.Join(err, rbErr)
			}
			return
		}
		err = tx.Commit(ctx)
	}()
	err = fn(tx)
	return err
}

// WithConn acquires a connection from pool, runs fn with it, and returns it to the
// pool when fn returns.
func WithConn(ctx context.Context, pool *postgres.Pool, fn func(*postgres.Conn) error) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	return fn(conn)
}

// Execute runs query on db and returns the CommandTag. It is a uniform entry point
// over *postgres.Pool, *postgres.Conn, and *postgres.Tx, convenient with a Builder.
func Execute(ctx context.Context, db Execer, query safe.Query, args ...any) (postgres.CommandTag, error) {
	return db.Exec(ctx, query, args...)
}

// Query runs query on db and returns the Rows. It is a uniform entry point over
// *postgres.Pool, *postgres.Conn, and *postgres.Tx, convenient with a Builder.
func Query(ctx context.Context, db Querier, query safe.Query, args ...any) (postgres.Rows, error) {
	return db.Query(ctx, query, args...)
}
