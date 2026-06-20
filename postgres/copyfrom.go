package postgres

import "github.com/jackc/pgx/v5"

// CopyFromSource is the source of rows for the CopyFrom methods. Build one with
// CopyFromRows, CopyFromSlice, or CopyFromFunc, or implement it directly.
type CopyFromSource = pgx.CopyFromSource

// CopyFromRows returns a CopyFromSource for an already-materialized [][]any.
func CopyFromRows(rows [][]any) CopyFromSource {
	return pgx.CopyFromRows(rows)
}

// CopyFromSlice returns a CopyFromSource that calls next for each of length rows.
// next returns the values for row i.
func CopyFromSlice(length int, next func(int) ([]any, error)) CopyFromSource {
	return pgx.CopyFromSlice(length, next)
}

// CopyFromFunc returns a CopyFromSource that calls next repeatedly until it
// returns a nil row, streaming rows without materializing them.
func CopyFromFunc(next func() (row []any, err error)) CopyFromSource {
	return pgx.CopyFromFunc(next)
}
