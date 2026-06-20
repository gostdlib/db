package postgres_test

import (
	"testing"

	"github.com/gostdlib/db/postgres"
)

// TestNewPoolOptionValidation checks the option validation that happens before any
// connection is attempted, so it needs no database.
func TestNewPoolOptionValidation(t *testing.T) {
	const dsn = "postgres://user:pass@localhost:5432/db"
	tests := []struct {
		name    string
		opts    []postgres.PoolOption
		wantErr bool
	}{
		{
			name: "Success: valid options build a pool",
			opts: []postgres.PoolOption{postgres.WithMaxConns(5)},
		},
		{
			name:    "Error: WithMaxConns must be positive",
			opts:    []postgres.PoolOption{postgres.WithMaxConns(0)},
			wantErr: true,
		},
		{
			name:    "Error: WithMinConns must be non-negative",
			opts:    []postgres.PoolOption{postgres.WithMinConns(-1)},
			wantErr: true,
		},
		{
			name:    "Error: MinConns exceeds MaxConns",
			opts:    []postgres.PoolOption{postgres.WithMinConns(10), postgres.WithMaxConns(5)},
			wantErr: true,
		},
	}

	for _, test := range tests {
		pool, err := postgres.NewPool(t.Context(), dsn, test.opts...)
		switch {
		case err == nil && test.wantErr:
			t.Errorf("TestNewPoolOptionValidation(%s): got err == nil, want err != nil", test.name)
		case err != nil && !test.wantErr:
			t.Errorf("TestNewPoolOptionValidation(%s): got err == %s, want err == nil", test.name, err)
		}
		if pool != nil {
			pool.Close()
		}
	}
}

// TestNewPoolConfigValidation checks that NewPoolConfig rejects a nil config and a
// contradictory MinConns/MaxConns pairing before attempting any connection.
func TestNewPoolConfigValidation(t *testing.T) {
	cfg, err := postgres.ParsePoolConfig("postgres://user:pass@localhost:5432/db")
	if err != nil {
		t.Fatalf("TestNewPoolConfigValidation: ParsePoolConfig: %v", err)
	}
	cfg.MinConns = 10
	cfg.MaxConns = 5

	if _, err := postgres.NewPoolConfig(t.Context(), cfg); err == nil {
		t.Errorf("TestNewPoolConfigValidation: got err == nil for MinConns > MaxConns, want err != nil")
	}
	if _, err := postgres.NewPoolConfig(t.Context(), nil); err == nil {
		t.Errorf("TestNewPoolConfigValidation: got err == nil for nil config, want err != nil")
	}
}
