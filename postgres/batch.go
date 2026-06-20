package postgres

import (
	"github.com/gostdlib/db/safe"
	"github.com/jackc/pgx/v5"
)

// Batch bundles multiple queries so they are sent in a single network round trip.
// Queue queries with Queue, then send the batch with Pool.SendBatch,
// Conn.SendBatch, or Tx.SendBatch. A Batch must only be sent once.
//
// The zero value is ready to use.
type Batch struct {
	raw pgx.Batch
}

// Queue adds query to the batch and returns the QueuedQuery, on which a result
// callback may be set.
func (b *Batch) Queue(query safe.Query, args ...any) *QueuedQuery {
	return &QueuedQuery{raw: b.raw.Queue(query.String(), args...)}
}

// Len returns the number of queued queries.
func (b *Batch) Len() int {
	return b.raw.Len()
}

// QueuedQuery is a query queued in a Batch. Set at most one of Query, QueryRow, or
// Exec to register a callback invoked when the batch result for this query is read.
type QueuedQuery struct {
	raw *pgx.QueuedQuery
}

// Query registers fn to be called with the Rows for this query when the batch is
// processed.
func (q *QueuedQuery) Query(fn func(rows Rows) error) {
	q.raw.Query(fn)
}

// QueryRow registers fn to be called with the Row for this query when the batch is
// processed.
func (q *QueuedQuery) QueryRow(fn func(row Row) error) {
	q.raw.QueryRow(fn)
}

// Exec registers fn to be called with the CommandTag for this query when the batch
// is processed.
func (q *QueuedQuery) Exec(fn func(ct CommandTag) error) {
	q.raw.Exec(fn)
}

// BatchResults reads the results of a sent Batch. Read each queued query's result
// in order with Exec, Query, or QueryRow, then call Close. Close must be called
// before the connection is used again.
type BatchResults struct {
	raw pgx.BatchResults
}

// Exec reads the next query's result as an Exec.
func (r *BatchResults) Exec() (CommandTag, error) {
	return r.raw.Exec()
}

// Query reads the next query's result as Rows.
func (r *BatchResults) Query() (Rows, error) {
	return r.raw.Query()
}

// QueryRow reads the next query's result as a Row.
func (r *BatchResults) QueryRow() Row {
	return r.raw.QueryRow()
}

// Close reads any unread results, invoking registered callbacks, and closes the
// batch operation.
func (r *BatchResults) Close() error {
	return r.raw.Close()
}
