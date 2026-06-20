package sqldb

import (
	"context"
	"errors"
)

// Beginner starts a transaction with the default isolation level. It is satisfied
// by *DB and *Conn.
type Beginner interface {
	Begin(ctx context.Context) (*Tx, error)
}

// TxBeginner starts a transaction with explicit options. It is satisfied by *DB and
// *Conn.
type TxBeginner interface {
	BeginTx(ctx context.Context, opts *TxOptions) (*Tx, error)
}

// InTx runs fn inside a transaction begun on db. It commits if fn returns nil and
// rolls back otherwise. If fn panics, the transaction is rolled back and the panic
// re-raised.
func InTx(ctx context.Context, db Beginner, fn func(*Tx) error) (err error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	return runTx(tx, fn)
}

// InTxOptions runs fn inside a transaction begun on db with opts. It commits if fn
// returns nil and rolls back otherwise.
func InTxOptions(ctx context.Context, db TxBeginner, opts *TxOptions, fn func(*Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	return runTx(tx, fn)
}

// runTx executes fn against tx and commits or rolls back. A panic in fn triggers a
// rollback and is re-raised.
func runTx(tx *Tx, fn func(*Tx) error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				err = errors.Join(err, rbErr)
			}
			return
		}
		err = tx.Commit()
	}()
	err = fn(tx)
	return err
}

// WithConn takes a connection from db, runs fn with it, and returns it to the pool
// when fn returns.
func WithConn(ctx context.Context, db *DB, fn func(*Conn) error) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return fn(conn)
}
