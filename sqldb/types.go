package sqldb

import (
	"database/sql"
	"database/sql/driver"
)

// These types carry no SQL-string-accepting method, so they are re-exported as
// aliases of their database/sql counterparts. Callers reference them through this
// package.
type (
	// Rows is the result set of a Query, read with Next and Scan.
	Rows = sql.Rows
	// Row is the result of a QueryRow, read with Scan.
	Row = sql.Row
	// Result is the result of an Exec: LastInsertId and RowsAffected.
	Result = sql.Result
	// ColumnType describes a column in a result set.
	ColumnType = sql.ColumnType
	// TxOptions sets the isolation level and read-only mode of a transaction.
	TxOptions = sql.TxOptions
	// IsolationLevel is a transaction isolation level (see the Level* constants).
	IsolationLevel = sql.IsolationLevel
	// NamedArg is a named query argument, created with Named.
	NamedArg = sql.NamedArg
	// RawBytes is a byte slice that holds a reference to memory owned by the
	// database itself; it is only valid until the next Scan/Next/Close.
	RawBytes = sql.RawBytes
	// Out is used to retrieve OUTPUT-parameter values from stored procedures.
	Out = sql.Out
	// DBStats is a snapshot of a DB's pool statistics.
	DBStats = sql.DBStats
	// Scanner is implemented by types that can scan a database value into themselves.
	Scanner = sql.Scanner
	// Valuer is implemented by types that can convert themselves to a database value.
	Valuer = driver.Valuer

	// Null and the Null* types wrap a value that may be NULL.
	NullString  = sql.NullString
	NullInt64   = sql.NullInt64
	NullInt32   = sql.NullInt32
	NullInt16   = sql.NullInt16
	NullByte    = sql.NullByte
	NullFloat64 = sql.NullFloat64
	NullBool    = sql.NullBool
	NullTime    = sql.NullTime
)

// Null is the generic nullable wrapper, for example Null[int] or Null[time.Time].
type Null[T any] = sql.Null[T]

// Sentinel errors re-exported so callers can test them with errors.Is.
var (
	// ErrNoRows is returned by Row.Scan when the query selected no rows.
	ErrNoRows = sql.ErrNoRows
	// ErrConnDone is returned when an operation is attempted on a returned Conn.
	ErrConnDone = sql.ErrConnDone
	// ErrTxDone is returned when an operation is attempted on a finished Tx.
	ErrTxDone = sql.ErrTxDone
)

// Transaction isolation levels for TxOptions.
const (
	LevelDefault         = sql.LevelDefault
	LevelReadUncommitted = sql.LevelReadUncommitted
	LevelReadCommitted   = sql.LevelReadCommitted
	LevelWriteCommitted  = sql.LevelWriteCommitted
	LevelRepeatableRead  = sql.LevelRepeatableRead
	LevelSnapshot        = sql.LevelSnapshot
	LevelSerializable    = sql.LevelSerializable
	LevelLinearizable    = sql.LevelLinearizable
)

// Named returns a NamedArg binding value to the query parameter named name.
func Named(name string, value any) NamedArg {
	return sql.Named(name, value)
}
