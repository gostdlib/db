package sqldb

// Collect reads every row from rows, calling scan once per row to produce a value,
// and returns the resulting slice. scan should call rows.Scan to read the current
// row's columns and must not call Next, Close, or Err itself. Collect always closes
// rows.
//
//	rows, err := db.Query(ctx, safe.NewSafe("SELECT id, name FROM users"))
//	if err != nil {
//		return err
//	}
//	users, err := sqldb.Collect(rows, func(r *sqldb.Rows) (User, error) {
//		var u User
//		err := r.Scan(&u.ID, &u.Name)
//		return u, err
//	})
func Collect[T any](rows *Rows, scan func(*Rows) (T, error)) ([]T, error) {
	defer rows.Close()
	var out []T
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// CollectOne reads the first row from rows with scan and returns it. It returns
// ErrNoRows if there are no rows. Any rows beyond the first are ignored. CollectOne
// always closes rows.
func CollectOne[T any](rows *Rows, scan func(*Rows) (T, error)) (T, error) {
	defer rows.Close()
	var zero T
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return zero, err
		}
		return zero, ErrNoRows
	}
	v, err := scan(rows)
	if err != nil {
		return zero, err
	}
	if err := rows.Err(); err != nil {
		return zero, err
	}
	return v, nil
}
