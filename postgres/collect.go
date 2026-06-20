package postgres

import "github.com/jackc/pgx/v5"

// CollectableRow is a row that can be read by the RowTo* functions.
type CollectableRow = pgx.CollectableRow

// RowToFunc maps a CollectableRow to a value of type T. The RowTo* functions in
// this package are RowToFunc values.
type RowToFunc[T any] = pgx.RowToFunc[T]

// CollectRows reads all rows with fn and returns the resulting slice. It closes
// rows. These helpers take Rows and execute no SQL, so they are thin re-exports.
func CollectRows[T any](rows Rows, fn RowToFunc[T]) ([]T, error) {
	return pgx.CollectRows(rows, fn)
}

// CollectOneRow reads the first row with fn and returns it. It returns ErrNoRows
// if there are no rows. It closes rows.
func CollectOneRow[T any](rows Rows, fn RowToFunc[T]) (T, error) {
	return pgx.CollectOneRow(rows, fn)
}

// CollectExactlyOneRow reads exactly one row with fn. It returns ErrNoRows if
// there are no rows and an error if there is more than one. It closes rows.
func CollectExactlyOneRow[T any](rows Rows, fn RowToFunc[T]) (T, error) {
	return pgx.CollectExactlyOneRow(rows, fn)
}

// AppendRows reads all rows with fn and appends them to slice. It closes rows.
func AppendRows[T any, S ~[]T](slice S, rows Rows, fn RowToFunc[T]) (S, error) {
	return pgx.AppendRows(slice, rows, fn)
}

// ForEachRow calls fn for each row after scanning it into scans. It closes rows
// and returns the CommandTag.
func ForEachRow(rows Rows, scans []any, fn func() error) (CommandTag, error) {
	return pgx.ForEachRow(rows, scans, fn)
}

// RowTo scans a row into a single value of type T.
func RowTo[T any](row CollectableRow) (T, error) { return pgx.RowTo[T](row) }

// RowToAddrOf scans a row into a single value of type T and returns its address.
func RowToAddrOf[T any](row CollectableRow) (*T, error) { return pgx.RowToAddrOf[T](row) }

// RowToMap scans a row into a map[string]any keyed by column name.
func RowToMap(row CollectableRow) (map[string]any, error) { return pgx.RowToMap(row) }

// RowToStructByName scans a row into a struct of type T, matching columns to
// fields by name (db struct tag, then field name).
func RowToStructByName[T any](row CollectableRow) (T, error) { return pgx.RowToStructByName[T](row) }

// RowToAddrOfStructByName is RowToStructByName returning the struct's address.
func RowToAddrOfStructByName[T any](row CollectableRow) (*T, error) {
	return pgx.RowToAddrOfStructByName[T](row)
}

// RowToStructByNameLax is RowToStructByName but tolerates a struct with more
// fields than the row has columns.
func RowToStructByNameLax[T any](row CollectableRow) (T, error) {
	return pgx.RowToStructByNameLax[T](row)
}

// RowToAddrOfStructByNameLax is RowToStructByNameLax returning the struct's address.
func RowToAddrOfStructByNameLax[T any](row CollectableRow) (*T, error) {
	return pgx.RowToAddrOfStructByNameLax[T](row)
}

// RowToStructByPos scans a row into a struct of type T, matching columns to
// exported fields by position.
func RowToStructByPos[T any](row CollectableRow) (T, error) { return pgx.RowToStructByPos[T](row) }

// RowToAddrOfStructByPos is RowToStructByPos returning the struct's address.
func RowToAddrOfStructByPos[T any](row CollectableRow) (*T, error) {
	return pgx.RowToAddrOfStructByPos[T](row)
}
