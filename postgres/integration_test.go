package postgres_test

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/gostdlib/db/postgres"
	"github.com/gostdlib/db/postgres/pgtype"
	"github.com/gostdlib/db/postgres/postgresx"
	"github.com/gostdlib/db/safe"
)

// dsn returns the test database DSN, or skips the test if POSTGRES_TEST_DSN is
// unset. Set it to a reachable Postgres, for example:
//
//	POSTGRES_TEST_DSN=postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable
func dsn(t *testing.T) string {
	t.Helper()
	d := os.Getenv("POSTGRES_TEST_DSN")
	if d == "" {
		t.Skip("POSTGRES_TEST_DSN not set; skipping Postgres integration test")
	}
	return d
}

func TestIntegrationPoolQueryExec(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn(t), postgres.WithMaxConns(4))
	if err != nil {
		t.Fatalf("TestIntegrationPoolQueryExec: NewPool: %v", err)
	}
	defer pool.Close()

	mustExec(ctx, t, pool, safe.NewSafe("DROP TABLE IF EXISTS pgwrap_users"))
	mustExec(ctx, t, pool, safe.NewSafe("CREATE TABLE pgwrap_users (id BIGINT PRIMARY KEY, name TEXT)"))

	tag, err := pool.Exec(ctx, safe.NewSafe("INSERT INTO pgwrap_users (id, name) VALUES ($1, $2), ($3, $4)"), 1, "ann", 2, "bob")
	if err != nil {
		t.Fatalf("TestIntegrationPoolQueryExec: insert: %v", err)
	}
	if tag.RowsAffected() != 2 {
		t.Errorf("TestIntegrationPoolQueryExec: RowsAffected = %d, want 2", tag.RowsAffected())
	}

	rows, err := pool.Query(ctx, safe.NewSafe("SELECT id, name FROM pgwrap_users ORDER BY id"))
	if err != nil {
		t.Fatalf("TestIntegrationPoolQueryExec: query: %v", err)
	}
	type user struct {
		ID   int64
		Name string
	}
	got, err := postgres.CollectRows(rows, postgres.RowToStructByName[user])
	if err != nil {
		t.Fatalf("TestIntegrationPoolQueryExec: collect: %v", err)
	}
	want := []user{{1, "ann"}, {2, "bob"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TestIntegrationPoolQueryExec: got %v, want %v", got, want)
	}
}

// TestIntegrationAcquireFunc proves AcquireFunc returns connections to the pool
// rather than destroying them, even when the callback calls Close on the connection
// (which a caller may reasonably do, since Close on a pooled conn returns it to the
// pool). It tracks the Postgres backend PID seen in each iteration: a returned
// connection is reused (few distinct PIDs), whereas a destroyed one forces a fresh
// backend every iteration (a distinct PID each time).
func TestIntegrationAcquireFunc(t *testing.T) {
	ctx := context.Background()
	const maxConns = 2
	pool, err := postgres.NewPool(ctx, dsn(t), postgres.WithMaxConns(maxConns))
	if err != nil {
		t.Fatalf("TestIntegrationAcquireFunc: NewPool: %v", err)
	}
	defer pool.Close()

	const iterations = 10
	pids := map[int32]bool{}
	for i := 0; i < iterations; i++ {
		err := pool.AcquireFunc(ctx, func(conn *postgres.Conn) error {
			var pid int32
			if err := conn.QueryRow(ctx, safe.NewSafe("SELECT pg_backend_pid()")).Scan(&pid); err != nil {
				return err
			}
			pids[pid] = true
			// A caller may Close the conn to return it to the pool; the deferred
			// release inside AcquireFunc must remain correct (idempotent).
			return conn.Close(ctx)
		})
		if err != nil {
			t.Fatalf("TestIntegrationAcquireFunc: iteration %d: %v", i, err)
		}
	}

	// With connections returned to the pool, the sequential loop reuses at most
	// maxConns backends. If they were destroyed, each iteration opens a new backend.
	if len(pids) > maxConns {
		t.Errorf("TestIntegrationAcquireFunc: %d distinct backend PIDs (want <= %d); conns were destroyed, not returned", len(pids), maxConns)
	}
}

func TestIntegrationTxSavepoint(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn(t))
	if err != nil {
		t.Fatalf("TestIntegrationTxSavepoint: NewPool: %v", err)
	}
	defer pool.Close()

	mustExec(ctx, t, pool, safe.NewSafe("DROP TABLE IF EXISTS pgwrap_sp"))
	mustExec(ctx, t, pool, safe.NewSafe("CREATE TABLE pgwrap_sp (id BIGINT)"))

	err = postgresx.InTx(ctx, pool, func(tx *postgres.Tx) error {
		if _, err := tx.Exec(ctx, safe.NewSafe("INSERT INTO pgwrap_sp (id) VALUES ($1)"), 1); err != nil {
			return err
		}
		// Nested savepoint that we roll back: the outer insert must survive.
		sp, err := tx.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := sp.Exec(ctx, safe.NewSafe("INSERT INTO pgwrap_sp (id) VALUES ($1)"), 2); err != nil {
			return err
		}
		return sp.Rollback(ctx)
	})
	if err != nil {
		t.Fatalf("TestIntegrationTxSavepoint: InTx: %v", err)
	}

	ids := selectIDs(ctx, t, pool, safe.NewSafe("SELECT id FROM pgwrap_sp ORDER BY id"))
	if want := []int64{1}; !reflect.DeepEqual(ids, want) {
		t.Errorf("TestIntegrationTxSavepoint: ids = %v, want %v (rolled-back savepoint must not persist)", ids, want)
	}
}

func TestIntegrationBatch(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn(t))
	if err != nil {
		t.Fatalf("TestIntegrationBatch: NewPool: %v", err)
	}
	defer pool.Close()

	mustExec(ctx, t, pool, safe.NewSafe("DROP TABLE IF EXISTS pgwrap_batch"))
	mustExec(ctx, t, pool, safe.NewSafe("CREATE TABLE pgwrap_batch (id BIGINT)"))

	var b postgres.Batch
	for i := 1; i <= 3; i++ {
		b.Queue(safe.NewSafe("INSERT INTO pgwrap_batch (id) VALUES ($1)"), i)
	}
	br := pool.SendBatch(ctx, &b)
	for i := 1; i <= 3; i++ {
		if _, err := br.Exec(); err != nil {
			t.Fatalf("TestIntegrationBatch: result %d: %v", i, err)
		}
	}
	if err := br.Close(); err != nil {
		t.Fatalf("TestIntegrationBatch: close: %v", err)
	}

	ids := selectIDs(ctx, t, pool, safe.NewSafe("SELECT id FROM pgwrap_batch ORDER BY id"))
	if want := []int64{1, 2, 3}; !reflect.DeepEqual(ids, want) {
		t.Errorf("TestIntegrationBatch: ids = %v, want %v", ids, want)
	}
}

func TestIntegrationCopyFrom(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn(t))
	if err != nil {
		t.Fatalf("TestIntegrationCopyFrom: NewPool: %v", err)
	}
	defer pool.Close()

	mustExec(ctx, t, pool, safe.NewSafe("DROP TABLE IF EXISTS pgwrap_copy"))
	mustExec(ctx, t, pool, safe.NewSafe("CREATE TABLE pgwrap_copy (id BIGINT, name TEXT)"))

	src := postgres.CopyFromRows([][]any{{int64(1), "a"}, {int64(2), "b"}, {int64(3), "c"}})
	n, err := pool.CopyFrom(ctx, postgres.Identifier{"pgwrap_copy"}, []string{"id", "name"}, src)
	if err != nil {
		t.Fatalf("TestIntegrationCopyFrom: CopyFrom: %v", err)
	}
	if n != 3 {
		t.Errorf("TestIntegrationCopyFrom: copied %d rows, want 3", n)
	}
}

func TestIntegrationListenNotify(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn(t))
	if err != nil {
		t.Fatalf("TestIntegrationListenNotify: NewPool: %v", err)
	}
	defer pool.Close()

	listener, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("TestIntegrationListenNotify: acquire: %v", err)
	}
	defer listener.Close(ctx)

	if _, err := listener.Exec(ctx, safe.NewSafe("LISTEN pgwrap_chan")); err != nil {
		t.Fatalf("TestIntegrationListenNotify: LISTEN: %v", err)
	}
	if _, err := pool.Exec(ctx, safe.NewSafe("NOTIFY pgwrap_chan, 'hello'")); err != nil {
		t.Fatalf("TestIntegrationListenNotify: NOTIFY: %v", err)
	}

	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	n, err := listener.WaitForNotification(waitCtx)
	if err != nil {
		t.Fatalf("TestIntegrationListenNotify: WaitForNotification: %v", err)
	}
	if n.Channel != "pgwrap_chan" || n.Payload != "hello" {
		t.Errorf("TestIntegrationListenNotify: got channel=%q payload=%q, want pgwrap_chan/hello", n.Channel, n.Payload)
	}
}

func TestIntegrationPgtypeScan(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn(t))
	if err != nil {
		t.Fatalf("TestIntegrationPgtypeScan: NewPool: %v", err)
	}
	defer pool.Close()

	var (
		num  pgtype.Numeric
		id   pgtype.UUID
		when pgtype.Timestamptz
		arr  pgtype.Array[int32]
	)
	q := safe.NewSafe("SELECT 1.5::numeric, '00000000-0000-0000-0000-000000000001'::uuid, now()::timestamptz, ARRAY[1,2,3]::int[]")
	if err := pool.QueryRow(ctx, q).Scan(&num, &id, &when, &arr); err != nil {
		t.Fatalf("TestIntegrationPgtypeScan: scan: %v", err)
	}
	if !num.Valid || !id.Valid || !when.Valid {
		t.Errorf("TestIntegrationPgtypeScan: a value scanned as invalid: num=%v id=%v when=%v", num.Valid, id.Valid, when.Valid)
	}
	if want := []int32{1, 2, 3}; !reflect.DeepEqual(arr.Elements, want) {
		t.Errorf("TestIntegrationPgtypeScan: array = %v, want %v", arr.Elements, want)
	}
}

// TestIntegrationPreventsInjection proves a malicious bound value is stored as data
// and cannot alter the statement: the DROP payload is stored verbatim and the table
// survives.
func TestIntegrationPreventsInjection(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn(t))
	if err != nil {
		t.Fatalf("TestIntegrationPreventsInjection: NewPool: %v", err)
	}
	defer pool.Close()

	mustExec(ctx, t, pool, safe.NewSafe("DROP TABLE IF EXISTS pgwrap_inj"))
	mustExec(ctx, t, pool, safe.NewSafe("CREATE TABLE pgwrap_inj (name TEXT)"))

	payload := "Robert'); DROP TABLE pgwrap_inj;--"
	b := postgresx.NewBuilder()
	b.Add("INSERT INTO ").Ident("pgwrap_inj").Add(" (name) VALUES (").Value(payload).Add(")")
	q, args, err := b.Build()
	if err != nil {
		t.Fatalf("TestIntegrationPreventsInjection: build: %v", err)
	}
	if _, err := pool.Exec(ctx, q, args...); err != nil {
		t.Fatalf("TestIntegrationPreventsInjection: exec: %v", err)
	}

	// The table must still exist and hold the payload verbatim.
	var got string
	if err := pool.QueryRow(ctx, safe.NewSafe("SELECT name FROM pgwrap_inj")).Scan(&got); err != nil {
		t.Fatalf("TestIntegrationPreventsInjection: select (table should survive): %v", err)
	}
	if got != payload {
		t.Errorf("TestIntegrationPreventsInjection: stored %q, want %q", got, payload)
	}
}

func mustExec(ctx context.Context, t *testing.T, pool *postgres.Pool, sql safe.Query) {
	t.Helper()
	if _, err := pool.Exec(ctx, sql); err != nil {
		t.Fatalf("%s: exec %q: %v", t.Name(), sql.String(), err)
	}
}

func selectIDs(ctx context.Context, t *testing.T, pool *postgres.Pool, query safe.Query) []int64 {
	t.Helper()
	rows, err := pool.Query(ctx, query)
	if err != nil {
		t.Fatalf("%s: query %q: %v", t.Name(), query.String(), err)
	}
	ids, err := postgres.CollectRows(rows, postgres.RowTo[int64])
	if err != nil {
		t.Fatalf("%s: collect: %v", t.Name(), err)
	}
	return ids
}
