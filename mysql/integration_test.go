package mysql_test

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/gostdlib/db/mysql"
	"github.com/gostdlib/db/safe"
	"github.com/gostdlib/db/sqldb"
)

// dsn returns the test database DSN, or skips the test if MYSQL_TEST_DSN is unset.
// Set it to a reachable MySQL or MariaDB, for example:
//
//	MYSQL_TEST_DSN="root:secret@tcp(localhost:3306)/test?parseTime=true&multiStatements=false"
func dsn(t *testing.T) string {
	t.Helper()
	d := os.Getenv("MYSQL_TEST_DSN")
	if d == "" {
		t.Skip("MYSQL_TEST_DSN not set; skipping MySQL/MariaDB integration test")
	}
	return d
}

func open(t *testing.T) *sqldb.DB {
	t.Helper()
	db, err := mysql.Open(dsn(t))
	if err != nil {
		t.Fatalf("%s: open: %v", t.Name(), err)
	}
	// Tolerate server/pool warm-up: ping until a real connection succeeds.
	var perr error
	for i := 0; i < 50; i++ {
		if perr = db.Ping(context.Background()); perr == nil {
			return db
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("%s: ping: %v", t.Name(), perr)
	return nil
}

func TestIntegrationQueryExec(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	defer db.Close()

	mustExec(ctx, t, db, safe.NewSafe("DROP TABLE IF EXISTS sqldb_users"))
	mustExec(ctx, t, db, safe.NewSafe("CREATE TABLE sqldb_users (id BIGINT PRIMARY KEY, name TEXT)"))

	res, err := db.Exec(ctx, safe.NewSafe("INSERT INTO sqldb_users (id, name) VALUES (?, ?), (?, ?)"), 1, "ann", 2, "bob")
	if err != nil {
		t.Fatalf("TestIntegrationQueryExec: insert: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 2 {
		t.Errorf("TestIntegrationQueryExec: RowsAffected = %d, want 2", n)
	}

	type user struct {
		id   int64
		name string
	}
	scan := func(r *sqldb.Rows) (user, error) {
		var u user
		err := r.Scan(&u.id, &u.name)
		return u, err
	}

	rows, err := db.Query(ctx, safe.NewSafe("SELECT id, name FROM sqldb_users ORDER BY id"))
	if err != nil {
		t.Fatalf("TestIntegrationQueryExec: query: %v", err)
	}
	got, err := sqldb.Collect(rows, scan)
	if err != nil {
		t.Fatalf("TestIntegrationQueryExec: collect: %v", err)
	}
	want := []user{{1, "ann"}, {2, "bob"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TestIntegrationQueryExec: got %v, want %v", got, want)
	}

	// CollectOne reads a single row; a no-row query yields ErrNoRows.
	one, err := sqldb.CollectOne(must(db.Query(ctx, safe.NewSafe("SELECT id, name FROM sqldb_users WHERE id = ?"), 2)), scan)
	if err != nil {
		t.Fatalf("TestIntegrationQueryExec: collectOne: %v", err)
	}
	if one != (user{2, "bob"}) {
		t.Errorf("TestIntegrationQueryExec: collectOne = %v, want {2 bob}", one)
	}
	missing := must(db.Query(ctx, safe.NewSafe("SELECT id, name FROM sqldb_users WHERE id = ?"), 999))
	if _, err := sqldb.CollectOne(missing, scan); err != sqldb.ErrNoRows {
		t.Errorf("TestIntegrationQueryExec: collectOne(missing) err = %v, want ErrNoRows", err)
	}
}

// must unwraps a (rows, err) pair in a test, failing via panic on error so it can be
// used inline. The panic is recovered by the test runner as a failure.
func must(rows *sqldb.Rows, err error) *sqldb.Rows {
	if err != nil {
		panic(err)
	}
	return rows
}

func TestIntegrationTxRollback(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	defer db.Close()

	mustExec(ctx, t, db, safe.NewSafe("DROP TABLE IF EXISTS sqldb_tx"))
	mustExec(ctx, t, db, safe.NewSafe("CREATE TABLE sqldb_tx (id BIGINT)"))

	// A transaction whose fn returns an error must roll back.
	wantErr := errSentinel
	err := sqldb.InTx(ctx, db, func(tx *sqldb.Tx) error {
		if _, err := tx.Exec(ctx, safe.NewSafe("INSERT INTO sqldb_tx (id) VALUES (?)"), 1); err != nil {
			return err
		}
		return wantErr
	})
	if err != wantErr {
		t.Fatalf("TestIntegrationTxRollback: InTx err = %v, want %v", err, wantErr)
	}

	var count int
	if err := db.QueryRow(ctx, safe.NewSafe("SELECT COUNT(*) FROM sqldb_tx")).Scan(&count); err != nil {
		t.Fatalf("TestIntegrationTxRollback: count: %v", err)
	}
	if count != 0 {
		t.Errorf("TestIntegrationTxRollback: rows = %d, want 0 (rollback must discard the insert)", count)
	}
}

func TestIntegrationPrepared(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	defer db.Close()

	mustExec(ctx, t, db, safe.NewSafe("DROP TABLE IF EXISTS sqldb_prep"))
	mustExec(ctx, t, db, safe.NewSafe("CREATE TABLE sqldb_prep (id BIGINT)"))

	stmt, err := db.Prepare(ctx, safe.NewSafe("INSERT INTO sqldb_prep (id) VALUES (?)"))
	if err != nil {
		t.Fatalf("TestIntegrationPrepared: prepare: %v", err)
	}
	defer stmt.Close()
	for i := 1; i <= 3; i++ {
		if _, err := stmt.Exec(ctx, i); err != nil {
			t.Fatalf("TestIntegrationPrepared: exec %d: %v", i, err)
		}
	}

	var sum int64
	if err := db.QueryRow(ctx, safe.NewSafe("SELECT COALESCE(SUM(id), 0) FROM sqldb_prep")).Scan(&sum); err != nil {
		t.Fatalf("TestIntegrationPrepared: sum: %v", err)
	}
	if sum != 6 {
		t.Errorf("TestIntegrationPrepared: sum = %d, want 6", sum)
	}
}

func TestIntegrationNullScan(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	defer db.Close()

	var present, missing sqldb.NullString
	if err := db.QueryRow(ctx, safe.NewSafe("SELECT 'hi', NULL")).Scan(&present, &missing); err != nil {
		t.Fatalf("TestIntegrationNullScan: scan: %v", err)
	}
	if !present.Valid || present.String != "hi" {
		t.Errorf("TestIntegrationNullScan: present = %+v, want {hi true}", present)
	}
	if missing.Valid {
		t.Errorf("TestIntegrationNullScan: missing.Valid = true, want false")
	}
}

// TestIntegrationPreventsInjection proves a malicious bound value is stored as data
// and cannot alter the statement: the DROP payload is stored verbatim via the
// Builder and the table survives.
func TestIntegrationPreventsInjection(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	defer db.Close()

	mustExec(ctx, t, db, safe.NewSafe("DROP TABLE IF EXISTS sqldb_inj"))
	mustExec(ctx, t, db, safe.NewSafe("CREATE TABLE sqldb_inj (name TEXT)"))

	payload := "Robert'); DROP TABLE sqldb_inj;--"
	b := db.Builder()
	b.Add("INSERT INTO ").Ident("sqldb_inj").Add(" (name) VALUES (").Value(payload).Add(")")
	q, args, err := b.Build()
	if err != nil {
		t.Fatalf("TestIntegrationPreventsInjection: build: %v", err)
	}
	if _, err := db.Exec(ctx, q, args...); err != nil {
		t.Fatalf("TestIntegrationPreventsInjection: exec: %v", err)
	}

	var got string
	if err := db.QueryRow(ctx, safe.NewSafe("SELECT name FROM sqldb_inj")).Scan(&got); err != nil {
		t.Fatalf("TestIntegrationPreventsInjection: select (table should survive): %v", err)
	}
	if got != payload {
		t.Errorf("TestIntegrationPreventsInjection: stored %q, want %q", got, payload)
	}
}

func mustExec(ctx context.Context, t *testing.T, db *sqldb.DB, query safe.Query) {
	t.Helper()
	if _, err := db.Exec(ctx, query); err != nil {
		t.Fatalf("%s: exec %q: %v", t.Name(), query.String(), err)
	}
}

// errSentinel is a fixed error used to trigger a transaction rollback.
var errSentinel = sentinel("rollback please")

type sentinel string

func (s sentinel) Error() string { return string(s) }
