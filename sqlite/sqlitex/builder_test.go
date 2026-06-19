package sqlitex

import (
	"reflect"
	"testing"

	"github.com/gostdlib/db/safe"
	"github.com/gostdlib/db/sqlite"
)

func TestBuilder(t *testing.T) {
	tests := []struct {
		name     string
		build    func(*Builder)
		wantSQL  string
		wantArgs []any
		wantErr  bool
	}{
		{
			name:    "Success: constant SQL only",
			build:   func(b *Builder) { b.Add("SELECT 1") },
			wantSQL: "SELECT 1",
		},
		{
			name:     "Success: a value is bound, not inlined",
			build:    func(b *Builder) { b.Add("SELECT * FROM t WHERE a = ").Value("x") },
			wantSQL:  "SELECT * FROM t WHERE a = ?",
			wantArgs: []any{"x"},
		},
		{
			name:    "Success: an identifier is quote-escaped",
			build:   func(b *Builder) { b.Add("SELECT ").Ident("col") },
			wantSQL: `SELECT "col"`,
		},
		{
			name:    "Success: an identifier with an embedded quote is escaped",
			build:   func(b *Builder) { b.Ident(`ev"il`) },
			wantSQL: `"ev""il"`,
		},
		{
			name:     "Success: In builds a placeholder list",
			build:    func(b *Builder) { b.Add("DELETE FROM t WHERE id").In(1, 2, 3) },
			wantSQL:  "DELETE FROM t WHERE id IN (?, ?, ?)",
			wantArgs: []any{1, 2, 3},
		},
		{
			name:    "Success: Keyword appends the matched allowed constant",
			build:   func(b *Builder) { b.Add("ORDER BY x ").Keyword("desc", "ASC", "DESC") },
			wantSQL: "ORDER BY x DESC",
		},
		{
			name:    "Error: an identifier hits a deny-list keyword",
			build:   func(b *Builder) { b.Ident("DROP") },
			wantErr: true,
		},
		{
			name:    "Error: an identifier hits a deny-list token",
			build:   func(b *Builder) { b.Ident("a;b") },
			wantErr: true,
		},
		{
			name:    "Error: an empty identifier",
			build:   func(b *Builder) { b.Ident("") },
			wantErr: true,
		},
		{
			name:    "Error: a keyword not in the allowed set",
			build:   func(b *Builder) { b.Keyword("evil", "ASC", "DESC") },
			wantErr: true,
		},
		{
			name:    "Error: In with no values is rejected rather than emitting invalid IN ()",
			build:   func(b *Builder) { b.Add("DELETE FROM t WHERE id").In() },
			wantErr: true,
		},
	}

	for _, test := range tests {
		b := NewBuilder()
		test.build(b)
		q, args, err := b.Build()
		switch {
		case err == nil && test.wantErr:
			t.Errorf("TestBuilder(%s): got err == nil, want err != nil", test.name)
			continue
		case err != nil && !test.wantErr:
			t.Errorf("TestBuilder(%s): got err == %s, want err == nil", test.name, err)
			continue
		case err != nil:
			if q.IsSafe() {
				t.Errorf("TestBuilder(%s): on error, IsSafe() = true, want false (Build must return a zero Query)", test.name)
			}
			continue
		}
		if q.String() != test.wantSQL {
			t.Errorf("TestBuilder(%s): SQL = %q, want %q", test.name, q.String(), test.wantSQL)
		}
		if !q.IsSafe() {
			t.Errorf("TestBuilder(%s): IsSafe() = false, want true", test.name)
		}
		if !reflect.DeepEqual(args, test.wantArgs) {
			t.Errorf("TestBuilder(%s): args = %v, want %v", test.name, args, test.wantArgs)
		}
	}
}

// TestBuilderPreventsInjection proves that a malicious value is bound as data and
// cannot alter the statement: the DROP payload is stored verbatim and the table
// survives.
func TestBuilderPreventsInjection(t *testing.T) {
	conn, err := sqlite.OpenConn(":memory:", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if err := ExecScript(conn, safe.NewSafe("CREATE TABLE users (name TEXT);")); err != nil {
		t.Fatal(err)
	}

	payloads := []string{
		`Robert'); DROP TABLE users;--`,
		`' OR '1'='1`,
		`x'); DELETE FROM users;--`,
	}
	for _, payload := range payloads {
		b := NewBuilder()
		b.Add("INSERT INTO users (name) VALUES (").Value(payload).Add(")")
		q, args, err := b.Build()
		if err != nil {
			t.Fatalf("TestBuilderPreventsInjection(%q): build err == %s, want nil", payload, err)
		}
		if err := Execute(conn, q, &ExecOptions{Args: args}); err != nil {
			t.Fatalf("TestBuilderPreventsInjection(%q): execute err == %s, want nil", payload, err)
		}
	}

	var got []string
	fn := func(stmt *sqlite.Stmt) error {
		got = append(got, stmt.ColumnText(0))
		return nil
	}
	// If any payload had executed as SQL, this SELECT would fail (table dropped)
	// or the rows would differ.
	if err := Execute(conn, safe.NewSafe("SELECT name FROM users ORDER BY rowid;"), &ExecOptions{ResultFunc: fn}); err != nil {
		t.Fatalf("TestBuilderPreventsInjection: users table query err == %s, want nil (table may have been dropped)", err)
	}
	if !reflect.DeepEqual(got, payloads) {
		t.Errorf("TestBuilderPreventsInjection: stored rows = %v, want %v", got, payloads)
	}
}

// TestBuilderIdentEscaping proves that a quoted identifier round-trips: a column
// whose name contains a double quote can be written and read back through Ident.
func TestBuilderIdentEscaping(t *testing.T) {
	conn, err := sqlite.OpenConn(":memory:", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if err := ExecScript(conn, safe.NewSafe(`CREATE TABLE t ("a""b" TEXT);`)); err != nil {
		t.Fatal(err)
	}

	ins := NewBuilder()
	ins.Add("INSERT INTO t (").Ident(`a"b`).Add(") VALUES (").Value("v").Add(")")
	q, args, err := ins.Build()
	if err != nil {
		t.Fatalf("TestBuilderIdentEscaping: insert build err == %s, want nil", err)
	}
	if err := Execute(conn, q, &ExecOptions{Args: args}); err != nil {
		t.Fatalf("TestBuilderIdentEscaping: insert execute err == %s, want nil", err)
	}

	sel := NewBuilder()
	sel.Add("SELECT ").Ident(`a"b`).Add(" FROM t")
	q, _, err = sel.Build()
	if err != nil {
		t.Fatalf("TestBuilderIdentEscaping: select build err == %s, want nil", err)
	}
	var got []string
	fn := func(stmt *sqlite.Stmt) error {
		got = append(got, stmt.ColumnText(0))
		return nil
	}
	if err := Execute(conn, q, &ExecOptions{ResultFunc: fn}); err != nil {
		t.Fatalf("TestBuilderIdentEscaping: select execute err == %s, want nil", err)
	}
	if want := []string{"v"}; !reflect.DeepEqual(got, want) {
		t.Errorf("TestBuilderIdentEscaping: got %v, want %v", got, want)
	}
}

// TestBuilderWithoutDenyList shows that disabling the deny list still escapes
// identifiers: a column named like a keyword is allowed and quoted.
func TestBuilderWithoutDenyList(t *testing.T) {
	b := NewBuilder(WithoutDenyList())
	b.Add("SELECT ").Ident("union")
	q, _, err := b.Build()
	if err != nil {
		t.Fatalf("TestBuilderWithoutDenyList: build err == %s, want nil", err)
	}
	if want := `SELECT "union"`; q.String() != want {
		t.Errorf("TestBuilderWithoutDenyList: SQL = %q, want %q", q.String(), want)
	}
}
