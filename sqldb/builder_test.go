package sqldb

import (
	"reflect"
	"testing"
)

func TestBuilder(t *testing.T) {
	mysql := NewDialect(QuestionMark, BacktickIdent)
	pg := NewDialect(DollarN, DoubleQuoteIdent)

	tests := []struct {
		name     string
		dialect  Dialect
		build    func(*Builder)
		wantSQL  string
		wantArgs []any
		wantErr  bool
	}{
		{
			name:    "Success: constant SQL only",
			dialect: mysql,
			build:   func(b *Builder) { b.Add("SELECT 1") },
			wantSQL: "SELECT 1",
		},
		{
			name:     "Success: MySQL binds a value to ? and backtick-quotes an identifier",
			dialect:  mysql,
			build:    func(b *Builder) { b.Add("SELECT ").Ident("col").Add(" FROM t WHERE a = ").Value("x") },
			wantSQL:  "SELECT `col` FROM t WHERE a = ?",
			wantArgs: []any{"x"},
		},
		{
			name:     "Success: MySQL In builds a ? placeholder list",
			dialect:  mysql,
			build:    func(b *Builder) { b.Add("DELETE FROM t WHERE id").In(1, 2, 3) },
			wantSQL:  "DELETE FROM t WHERE id IN (?, ?, ?)",
			wantArgs: []any{1, 2, 3},
		},
		{
			name:    "Success: MySQL escapes an embedded backtick",
			dialect: mysql,
			build:   func(b *Builder) { b.Ident("ev`il") },
			wantSQL: "`ev``il`",
		},
		{
			name:    "Success: the same builder code yields Postgres $n and double quotes under the pg dialect",
			dialect: pg,
			build: func(b *Builder) {
				b.Add("SELECT ").Ident("col").Add(" FROM t WHERE a = ").Value("x").Add(" AND b = ").Value(2)
			},
			wantSQL:  `SELECT "col" FROM t WHERE a = $1 AND b = $2`,
			wantArgs: []any{"x", 2},
		},
		{
			name:    "Success: Keyword appends the matched allowed constant",
			dialect: mysql,
			build:   func(b *Builder) { b.Add("ORDER BY x ").Keyword("desc", "ASC", "DESC") },
			wantSQL: "ORDER BY x DESC",
		},
		{
			name:    "Error: an identifier hits a deny-list keyword",
			dialect: mysql,
			build:   func(b *Builder) { b.Ident("DROP") },
			wantErr: true,
		},
		{
			name:    "Error: an empty identifier",
			dialect: mysql,
			build:   func(b *Builder) { b.Ident("") },
			wantErr: true,
		},
		{
			name:    "Error: a keyword not in the allowed set",
			dialect: mysql,
			build:   func(b *Builder) { b.Keyword("evil", "ASC", "DESC") },
			wantErr: true,
		},
		{
			name:    "Error: In with no values is rejected rather than emitting invalid IN ()",
			dialect: mysql,
			build:   func(b *Builder) { b.Add("DELETE FROM t WHERE id").In() },
			wantErr: true,
		},
	}

	for _, test := range tests {
		b := NewBuilder(test.dialect)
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
