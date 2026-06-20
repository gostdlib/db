package postgres_test

import (
	"context"
	"fmt"

	"github.com/gostdlib/db/postgres"
	"github.com/gostdlib/db/postgres/pgtype"
	"github.com/gostdlib/db/postgres/postgresx"
	"github.com/gostdlib/db/safe"
)

// These examples exercise the full surface using only the postgres packages. They
// have no // Output: line, so the test binary compiles them (proving the surface is
// reachable without importing pgx) but does not run them. See TestNoPgxImport.

const exampleDSN = "postgres://user:pass@localhost:5432/db"

func ExampleNewPool() {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, exampleDSN, postgres.WithMaxConns(10))
	if err != nil {
		return
	}
	defer pool.Close()

	rows, err := pool.Query(ctx, safe.NewSafe("SELECT id, name FROM users WHERE active = $1"), true)
	if err != nil {
		return
	}

	type user struct {
		ID   int64
		Name string
	}
	users, err := postgres.CollectRows(rows, postgres.RowToStructByName[user])
	if err != nil {
		return
	}
	fmt.Println(users)
}

func ExampleBuilder() {
	b := postgresx.NewBuilder()
	b.Add("SELECT id FROM ").Ident("users").
		Add(" WHERE name = ").Value("bob").
		Add(" ORDER BY ").Ident("created").Add(" ").Keyword("desc", "ASC", "DESC")
	q, args, err := b.Build()
	if err != nil {
		return
	}
	fmt.Println(q.String(), args)
}

func ExampleInTx() {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, exampleDSN)
	if err != nil {
		return
	}
	defer pool.Close()

	err = postgresx.InTx(ctx, pool, func(tx *postgres.Tx) error {
		if _, err := tx.Exec(ctx, safe.NewSafe("INSERT INTO t (id) VALUES ($1)"), 1); err != nil {
			return err
		}
		// A nested Begin opens a savepoint.
		sp, err := tx.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := sp.Exec(ctx, safe.NewSafe("INSERT INTO t (id) VALUES ($1)"), 2); err != nil {
			return sp.Rollback(ctx)
		}
		return sp.Commit(ctx)
	})
	_ = err
}

func ExampleBatch() {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, exampleDSN)
	if err != nil {
		return
	}
	defer pool.Close()

	var b postgres.Batch
	b.Queue(safe.NewSafe("INSERT INTO t (id) VALUES ($1)"), 1)
	b.Queue(safe.NewSafe("INSERT INTO t (id) VALUES ($1)"), 2)

	br := pool.SendBatch(ctx, &b)
	defer br.Close()
	if _, err := br.Exec(); err != nil {
		return
	}
}

func ExampleConn_copyFrom() {
	ctx := context.Background()
	conn, err := postgres.Connect(ctx, exampleDSN)
	if err != nil {
		return
	}
	defer conn.Close(ctx)

	_, err = conn.CopyFrom(ctx, postgres.Identifier{"users"}, []string{"id", "name"}, postgres.CopyFromRows([][]any{{1, "a"}, {2, "b"}}))
	_ = err
}

func ExampleConn_pgtypeScan() {
	ctx := context.Background()
	conn, err := postgres.Connect(ctx, exampleDSN)
	if err != nil {
		return
	}
	defer conn.Close(ctx)

	var (
		n    pgtype.Numeric
		id   pgtype.UUID
		when pgtype.Timestamptz
		tags pgtype.Array[string]
	)
	err = conn.QueryRow(ctx, safe.NewSafe("SELECT amount, id, created, tags FROM accounts WHERE id = $1"), id).Scan(&n, &id, &when, &tags)
	_ = err

	// Custom types register on the type map without importing pgx.
	_ = conn.TypeMap()
}

func ExampleConn_listenNotify() {
	ctx := context.Background()
	conn, err := postgres.Connect(ctx, exampleDSN)
	if err != nil {
		return
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, safe.NewSafe("LISTEN events")); err != nil {
		return
	}
	n, err := conn.WaitForNotification(ctx)
	if err != nil {
		return
	}
	fmt.Println(n.Channel, n.Payload)
}
