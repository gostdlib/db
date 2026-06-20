package postgres

import (
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// These types carry no SQL-string-accepting method, so they are re-exported as
// aliases. Callers reference them through this package and never import pgx.
type (
	// Rows is the result set of a Query. Scan, Next, Values, and FieldDescriptions
	// read it; none accept SQL.
	Rows = pgx.Rows
	// Row is the result of a QueryRow, read with Scan.
	Row = pgx.Row
	// CommandTag is the result of an Exec: rows affected and the command type.
	CommandTag = pgconn.CommandTag
	// FieldDescription describes one column in a result set.
	FieldDescription = pgconn.FieldDescription
	// Identifier is a Postgres identifier (such as a table or column name) for use
	// with CopyFrom. Its Sanitize method quotes it; it executes no SQL.
	Identifier = pgx.Identifier
	// NamedArgs maps argument names to values for a query that uses @name placeholders.
	NamedArgs = pgx.NamedArgs
	// QueryRewriter rewrites a query and its arguments before execution.
	QueryRewriter = pgx.QueryRewriter
	// TxOptions controls the isolation level, access mode, and deferrability of a
	// transaction started with BeginTx.
	TxOptions = pgx.TxOptions
	// TxIsoLevel is a transaction isolation level (see Serializable, RepeatableRead, ...).
	TxIsoLevel = pgx.TxIsoLevel
	// TxAccessMode is a transaction access mode (see ReadWrite, ReadOnly).
	TxAccessMode = pgx.TxAccessMode
	// TxDeferrableMode is a transaction deferrability mode (see Deferrable, NotDeferrable).
	TxDeferrableMode = pgx.TxDeferrableMode
	// QueryExecMode selects how a query is executed (see the QueryExecMode* constants).
	QueryExecMode = pgx.QueryExecMode
	// QueryResultFormats selects the result format (text or binary) per result column.
	QueryResultFormats = pgx.QueryResultFormats
	// QueryResultFormatsByOID selects the result format per column by type OID.
	QueryResultFormatsByOID = pgx.QueryResultFormatsByOID
	// Notification is an asynchronous notification received via LISTEN/NOTIFY.
	Notification = pgconn.Notification
	// PgError is an error reported by the Postgres server, with a SQLSTATE Code.
	PgError = pgconn.PgError
	// StatementDescription describes a prepared statement.
	StatementDescription = pgconn.StatementDescription
	// LargeObjects is the API for working with Postgres large objects within a Tx.
	LargeObjects = pgx.LargeObjects
	// LargeObject is an opened Postgres large object.
	LargeObject = pgx.LargeObject
	// Stat is a snapshot of a Pool's statistics.
	Stat = pgxpool.Stat
)

// Sentinel errors re-exported so callers can test them with errors.Is without
// importing pgx.
var (
	// ErrNoRows is returned by QueryRow's Scan (and the CollectOneRow helpers) when
	// a query selects no rows.
	ErrNoRows = pgx.ErrNoRows
	// ErrTxClosed is returned when Commit or Rollback is called on a closed Tx.
	ErrTxClosed = pgx.ErrTxClosed
	// ErrTxCommitRollback is returned when a Commit unexpectedly resulted in a rollback.
	ErrTxCommitRollback = pgx.ErrTxCommitRollback
)

// Transaction isolation levels, access modes, and deferrability modes for TxOptions.
const (
	Serializable    = pgx.Serializable
	RepeatableRead  = pgx.RepeatableRead
	ReadCommitted   = pgx.ReadCommitted
	ReadUncommitted = pgx.ReadUncommitted

	ReadWrite = pgx.ReadWrite
	ReadOnly  = pgx.ReadOnly

	Deferrable    = pgx.Deferrable
	NotDeferrable = pgx.NotDeferrable
)

// Query execution modes for ConnConfig.DefaultQueryExecMode and QueryExecMode arguments.
const (
	QueryExecModeCacheStatement = pgx.QueryExecModeCacheStatement
	QueryExecModeCacheDescribe  = pgx.QueryExecModeCacheDescribe
	QueryExecModeDescribeExec   = pgx.QueryExecModeDescribeExec
	QueryExecModeExec           = pgx.QueryExecModeExec
	QueryExecModeSimpleProtocol = pgx.QueryExecModeSimpleProtocol
)
