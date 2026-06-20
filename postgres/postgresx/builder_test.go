package postgresx

import (
	"reflect"
	"testing"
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
			name:     "Success: a value is bound to $1, not inlined",
			build:    func(b *Builder) { b.Add("SELECT * FROM t WHERE a = ").Value("x") },
			wantSQL:  "SELECT * FROM t WHERE a = $1",
			wantArgs: []any{"x"},
		},
		{
			name:     "Success: placeholders are numbered in order",
			build:    func(b *Builder) { b.Add("SELECT * FROM t WHERE a = ").Value("x").Add(" AND b = ").Value(2) },
			wantSQL:  "SELECT * FROM t WHERE a = $1 AND b = $2",
			wantArgs: []any{"x", 2},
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
			name:     "Success: In builds a numbered placeholder list",
			build:    func(b *Builder) { b.Add("DELETE FROM t WHERE id").In(1, 2, 3) },
			wantSQL:  "DELETE FROM t WHERE id IN ($1, $2, $3)",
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
