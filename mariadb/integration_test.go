package mariadb_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/gostdlib/db/mariadb"
	"github.com/gostdlib/db/safe"
)

// TestIntegrationOpen is a smoke test proving mariadb.Open yields a working pool. It
// reads MARIADB_TEST_DSN (falling back to MYSQL_TEST_DSN) and skips if neither is
// set. The full sqldb behavior is covered by the mysql package's suite.
func TestIntegrationOpen(t *testing.T) {
	dsn := os.Getenv("MARIADB_TEST_DSN")
	if dsn == "" {
		dsn = os.Getenv("MYSQL_TEST_DSN")
	}
	if dsn == "" {
		t.Skip("MARIADB_TEST_DSN/MYSQL_TEST_DSN not set; skipping MariaDB integration test")
	}

	db, err := mariadb.Open(dsn)
	if err != nil {
		t.Fatalf("TestIntegrationOpen: open: %v", err)
	}
	defer db.Close()

	// Tolerate server/pool warm-up.
	var perr error
	for i := 0; i < 50; i++ {
		if perr = db.Ping(context.Background()); perr == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if perr != nil {
		t.Fatalf("TestIntegrationOpen: ping: %v", perr)
	}

	var got int
	if err := db.QueryRow(context.Background(), safe.NewSafe("SELECT 1 + ?"), 40).Scan(&got); err != nil {
		t.Fatalf("TestIntegrationOpen: query: %v", err)
	}
	if got != 41 {
		t.Errorf("TestIntegrationOpen: got %d, want 41", got)
	}
}
