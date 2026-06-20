package mariadb_test

import (
	"context"
	"fmt"

	"github.com/gostdlib/db/mariadb"
	"github.com/gostdlib/db/safe"
)

// This example uses only the mariadb and safe packages. It has no // Output: line,
// so the test binary compiles it (proving the surface is reachable without
// importing the driver) but does not run it. See TestNoDriverImport.

func ExampleOpen() {
	ctx := context.Background()
	db, err := mariadb.Open("user:pass@tcp(localhost:3306)/db?parseTime=true")
	if err != nil {
		return
	}
	defer db.Close()

	var name string
	if err := db.QueryRow(ctx, safe.NewSafe("SELECT name FROM users WHERE id = ?"), 1).Scan(&name); err != nil {
		return
	}
	fmt.Println(name)
}
