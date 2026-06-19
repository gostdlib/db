package build

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// fakeDialect is a minimal Dialect for exercising a Query builder.
type fakeDialect struct{}

func (fakeDialect) QuoteIdent(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("empty identifier")
	}
	return `"` + strings.ReplaceAll(raw, `"`, `""`) + `"`, nil
}

// Placeholder numbers the parameter so tests catch a wrong/duplicated index
// (SQLite accepts the ?NNN form).
func (fakeDialect) Placeholder(n int) string {
	return fmt.Sprintf("?%d", n)
}

func TestDenyListCheck(t *testing.T) {
	tests := []struct {
		name    string
		deny    DenyList
		input   string
		wantErr bool
	}{
		{name: "Success: default allows a normal identifier", deny: DefaultDenyList(), input: "user_name"},
		{name: "Success: a keyword as a substring of a larger word is allowed", deny: DefaultDenyList(), input: "backdrop"},
		{name: "Success: default allows a snake_case identifier whose segment is a keyword", deny: DefaultDenyList(), input: "union_id"},
		{name: "Success: default allows an identifier prefixed by a keyword", deny: DefaultDenyList(), input: "drop_count"},
		{name: "Success: zero value allows a keyword", deny: DenyList{}, input: "DROP"},
		{name: "Error: default rejects the DROP keyword", deny: DefaultDenyList(), input: "DROP", wantErr: true},
		{name: "Error: default rejects a lowercased keyword", deny: DefaultDenyList(), input: "drop", wantErr: true},
		{name: "Error: default rejects a semicolon token", deny: DefaultDenyList(), input: "a;b", wantErr: true},
		{name: "Error: default rejects a comment token", deny: DefaultDenyList(), input: "a--b", wantErr: true},
		{name: "Error: zero value rejects a NUL byte", deny: DenyList{}, input: "a\x00b", wantErr: true},
	}

	for _, test := range tests {
		err := test.deny.check(test.input)
		switch {
		case err == nil && test.wantErr:
			t.Errorf("TestDenyListCheck(%s): got err == nil, want err != nil", test.name)
		case err != nil && !test.wantErr:
			t.Errorf("TestDenyListCheck(%s): got err == %s, want err == nil", test.name, err)
		}
	}
}

// TestNewDenyListCopiesTokens verifies NewDenyList does not retain (alias) the
// caller's tokens slice, so a later mutation of that slice cannot change screening.
func TestNewDenyListCopiesTokens(t *testing.T) {
	tokens := []string{";"}
	d := NewDenyList(tokens, nil)
	tokens[0] = "Z" // mutate the caller's slice after construction
	if err := d.check("a;b"); err == nil {
		t.Errorf("TestNewDenyListCopiesTokens: got err == nil, want err != nil; NewDenyList aliased the caller's tokens slice")
	}
}

func TestQuery(t *testing.T) {
	tests := []struct {
		name     string
		build    func(*Query)
		wantSQL  string
		wantArgs []any
		wantErr  bool
	}{
		{
			name:    "Success: trusted text is appended verbatim",
			build:   func(b *Query) { b.Trusted("SELECT 1") },
			wantSQL: "SELECT 1",
		},
		{
			name:     "Success: a value records an argument and a placeholder",
			build:    func(b *Query) { b.Trusted("a = "); b.Value(7) },
			wantSQL:  "a = ?1",
			wantArgs: []any{7},
		},
		{
			name:    "Success: an identifier is quote-escaped",
			build:   func(b *Query) { b.Ident("col") },
			wantSQL: `"col"`,
		},
		{
			name:     "Success: a values list emits one numbered placeholder per value",
			build:    func(b *Query) { b.Values(1, 2, 3) },
			wantSQL:  "?1, ?2, ?3",
			wantArgs: []any{1, 2, 3},
		},
		{
			name:    "Success: a keyword matching the allowed set is appended",
			build:   func(b *Query) { b.Keyword("desc", "ASC", "DESC") },
			wantSQL: "DESC",
		},
		{
			name:    "Error: an identifier rejected by the deny list",
			build:   func(b *Query) { b.Ident("DROP") },
			wantErr: true,
		},
		{
			name:    "Error: an identifier rejected by the dialect",
			build:   func(b *Query) { b.Ident("") },
			wantErr: true,
		},
		{
			name:    "Error: a keyword not in the allowed set",
			build:   func(b *Query) { b.Keyword("evil", "ASC", "DESC") },
			wantErr: true,
		},
		{
			name:    "Error: the first error is sticky and stops later steps",
			build:   func(b *Query) { b.Ident("DROP"); b.Trusted(" more"); b.Value(1) },
			wantErr: true,
		},
	}

	for _, test := range tests {
		b := New(fakeDialect{}, DefaultDenyList())
		test.build(b)
		q, args, err := b.Build()
		switch {
		case err == nil && test.wantErr:
			t.Errorf("TestQuery(%s): got err == nil, want err != nil", test.name)
			continue
		case err != nil && !test.wantErr:
			t.Errorf("TestQuery(%s): got err == %s, want err == nil", test.name, err)
			continue
		case err != nil:
			if q.IsSafe() {
				t.Errorf("TestQuery(%s): on error, IsSafe() = true, want false (Build must return a zero Query)", test.name)
			}
			continue
		}
		if q.String() != test.wantSQL {
			t.Errorf("TestQuery(%s): SQL = %q, want %q", test.name, q.String(), test.wantSQL)
		}
		if !q.IsSafe() {
			t.Errorf("TestQuery(%s): IsSafe() = false, want true", test.name)
		}
		if !reflect.DeepEqual(args, test.wantArgs) {
			t.Errorf("TestQuery(%s): args = %v, want %v", test.name, args, test.wantArgs)
		}
	}
}
