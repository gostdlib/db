package mysql_test

import (
	"context"
	"fmt"

	"github.com/gostdlib/db/mysql"
	"github.com/gostdlib/db/safe"
	"github.com/gostdlib/db/sqldb"
)

// These examples exercise the surface using only the mysql, sqldb, and safe
// packages. They have no // Output: line, so the test binary compiles them (proving
// the surface is reachable without importing the driver) but does not run them. See
// TestNoDriverImport.

const exampleDSN = "user:pass@tcp(localhost:3306)/db?parseTime=true"

func ExampleOpen() {
	ctx := context.Background()
	db, err := mysql.Open(exampleDSN)
	if err != nil {
		return
	}
	defer db.Close()
	db.SetMaxOpenConns(10)

	rows, err := db.Query(ctx, safe.NewSafe("SELECT id, name FROM users WHERE active = ?"), true)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id   int64
			name string
		)
		if err := rows.Scan(&id, &name); err != nil {
			return
		}
		fmt.Println(id, name)
	}
}

func ExampleDB_builder() {
	ctx := context.Background()
	db, err := mysql.Open(exampleDSN)
	if err != nil {
		return
	}
	defer db.Close()

	// The builder is preconfigured for MySQL (? placeholders, backtick identifiers).
	b := db.Builder()
	b.Add("SELECT id FROM ").Ident("users").
		Add(" WHERE name = ").Value("bob").
		Add(" ORDER BY ").Ident("created").Add(" ").Keyword("desc", "ASC", "DESC")
	q, args, err := b.Build()
	if err != nil {
		return
	}
	if _, err := db.Query(ctx, q, args...); err != nil {
		return
	}
}

func ExampleInTx() {
	ctx := context.Background()
	db, err := mysql.Open(exampleDSN)
	if err != nil {
		return
	}
	defer db.Close()

	err = sqldb.InTx(ctx, db, func(tx *sqldb.Tx) error {
		res, err := tx.Exec(ctx, safe.NewSafe("INSERT INTO t (name) VALUES (?)"), "a")
		if err != nil {
			return err
		}
		_, err = res.LastInsertId()
		return err
	})
	_ = err
}

func ExampleDB_nullScan() {
	ctx := context.Background()
	db, err := mysql.Open(exampleDSN)
	if err != nil {
		return
	}
	defer db.Close()

	var nickname sqldb.NullString
	err = db.QueryRow(ctx, safe.NewSafe("SELECT nickname FROM users WHERE id = ?"), 1).Scan(&nickname)
	if err != nil {
		return
	}
	if nickname.Valid {
		fmt.Println(nickname.String)
	}
}
