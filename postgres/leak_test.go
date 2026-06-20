package postgres_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestNoPgxImport proves that example_test.go — which exercises the full surface
// (pool, query, builder, collect, tx + savepoint, batch, copyfrom, pgtype scan,
// listen/notify) — does so without importing pgx. If any required capability
// forced a github.com/jackc import, the example would not compile pgx-free and this
// guard would catch it.
func TestNoPgxImport(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example_test.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("TestNoPgxImport: parsing example_test.go: %v", err)
	}
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if strings.HasPrefix(path, "github.com/jackc/") {
			t.Errorf("TestNoPgxImport: example_test.go imports %q; the wrapper must hide pgx from callers", path)
		}
	}
}
