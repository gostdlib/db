package sqlitex

import (
	"strings"
	"testing"

	"github.com/gostdlib/db/safe"
	"github.com/gostdlib/db/sqlite"
)

// FuzzBuilderIdent asserts the core identifier-safety property: any string passed
// to Ident is either rejected, or escaped such that SQLite parses it as EXACTLY
// one identifier with the original name. The deny list is disabled so this tests
// the quote-escaping itself (the primary defense), not the secondary screening.
func FuzzBuilderIdent(f *testing.F) {
	seeds := []string{
		"col", `a"b`, "a b", "select", "DROP TABLE x", "", "a;b",
		`"`, `""`, `") ; DROP TABLE t --`, "你好", "a\tb", "a\nb",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, name string) {
		b := NewBuilder(WithoutDenyList())
		b.Add("CREATE TABLE t (").Ident(name).Add(" INTEGER)")
		q, _, err := b.Build()
		if err != nil {
			// Rejected (empty or NUL byte) is an acceptable, safe outcome.
			return
		}

		conn, err := sqlite.OpenConn(":memory:", 0)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()

		// A correctly-escaped identifier must always produce a valid CREATE.
		// A failure here means the escaping did not fully neutralize the input.
		if err := ExecScript(conn, q); err != nil {
			t.Fatalf("FuzzBuilderIdent: escaped identifier failed to execute: name=%q sql=%q err=%v", name, q.String(), err)
		}

		var cols []string
		fn := func(stmt *sqlite.Stmt) error {
			cols = append(cols, stmt.ColumnText(1)) // table_info column 1 is "name"
			return nil
		}
		if err := Execute(conn, safe.NewSafe("PRAGMA table_info(t);"), &ExecOptions{ResultFunc: fn}); err != nil {
			t.Fatalf("FuzzBuilderIdent: table_info failed: name=%q err=%v", name, err)
		}
		if len(cols) != 1 || cols[0] != name {
			t.Fatalf("FuzzBuilderIdent: identifier did not round-trip as a single column: name=%q got=%q sql=%q", name, cols, q.String())
		}
	})
}

// FuzzBuilderValue asserts the core value-safety property: any string passed to
// Value is bound as data and cannot change the statement. A pre-existing sentinel
// row must survive and exactly one new row must be inserted, regardless of the
// payload. When the payload has no NUL byte, it must also round-trip unchanged.
func FuzzBuilderValue(f *testing.F) {
	seeds := []string{
		"x", `Robert'); DROP TABLE users;--`, "' OR '1'='1", "",
		"); DELETE FROM users; --", "你好", "a\x00b", `"quoted"`,
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, v string) {
		conn, err := sqlite.OpenConn(":memory:", 0)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()

		const setup = "CREATE TABLE users (name TEXT, sentinel INTEGER);\n" +
			"INSERT INTO users (name, sentinel) VALUES ('keep', 1);"
		if err := ExecScript(conn, safe.NewSafe(setup)); err != nil {
			t.Fatal(err)
		}

		b := NewBuilder()
		b.Add("INSERT INTO users (name, sentinel) VALUES (").Value(v).Add(", 2)")
		q, args, err := b.Build()
		if err != nil {
			// The Value path must never error: values are always bindable.
			t.Fatalf("FuzzBuilderValue: build err=%v for value=%q", err, v)
		}
		if err := Execute(conn, q, &ExecOptions{Args: args}); err != nil {
			t.Fatalf("FuzzBuilderValue: execute err=%v sql=%q value=%q", err, q.String(), v)
		}

		total := scalarInt(t, conn, safe.NewSafe("SELECT count(*) FROM users;"))
		survived := scalarInt(t, conn, safe.NewSafe("SELECT count(*) FROM users WHERE sentinel = 1;"))
		inserted := scalarInt(t, conn, safe.NewSafe("SELECT count(*) FROM users WHERE sentinel = 2;"))
		switch {
		case total != 2:
			t.Fatalf("FuzzBuilderValue: row count = %d, want 2 (injection altered the table) value=%q", total, v)
		case survived != 1:
			t.Fatalf("FuzzBuilderValue: sentinel row count = %d, want 1 (injection deleted data) value=%q", survived, v)
		case inserted != 1:
			t.Fatalf("FuzzBuilderValue: inserted row count = %d, want 1 value=%q", inserted, v)
		}

		if strings.IndexByte(v, 0) >= 0 {
			return // NUL-in-TEXT round-tripping is out of scope for this property.
		}
		got := scalarText(t, conn, safe.NewSafe("SELECT name FROM users WHERE sentinel = 2;"))
		if got != v {
			t.Fatalf("FuzzBuilderValue: value did not round-trip: got=%q want=%q", got, v)
		}
	})
}

func scalarInt(t *testing.T, conn *sqlite.Conn, query safe.Query) int64 {
	t.Helper()
	var out int64
	fn := func(stmt *sqlite.Stmt) error {
		out = stmt.ColumnInt64(0)
		return nil
	}
	if err := Execute(conn, query, &ExecOptions{ResultFunc: fn}); err != nil {
		t.Fatalf("scalarInt(%q): %v", query.String(), err)
	}
	return out
}

func scalarText(t *testing.T, conn *sqlite.Conn, query safe.Query) string {
	t.Helper()
	var out string
	fn := func(stmt *sqlite.Stmt) error {
		out = stmt.ColumnText(0)
		return nil
	}
	if err := Execute(conn, query, &ExecOptions{ResultFunc: fn}); err != nil {
		t.Fatalf("scalarText(%q): %v", query.String(), err)
	}
	return out
}
