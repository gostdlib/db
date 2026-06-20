package mysql_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestNoDriverImport proves that example_test.go — which exercises the surface
// (open, query, builder, tx, NULL scan) — does so without importing the
// go-sql-driver/mysql driver. The adapter must hide the driver from callers.
func TestNoDriverImport(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example_test.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("TestNoDriverImport: parsing example_test.go: %v", err)
	}
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if strings.HasPrefix(path, "github.com/go-sql-driver/") {
			t.Errorf("TestNoDriverImport: example_test.go imports %q; the adapter must hide the driver from callers", path)
		}
	}
}
