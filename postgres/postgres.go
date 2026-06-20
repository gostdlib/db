package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens a single connection using connString (a keyword/value or URL DSN).
// For most applications, prefer NewPool. The caller must Close the returned Conn.
func Connect(ctx context.Context, connString string) (*Conn, error) {
	c, err := pgx.Connect(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("postgres: connect: %w", err)
	}
	return newConn(c), nil
}

// ConnectConfig opens a single connection using cfg (from ParseConfig). The caller
// must Close the returned Conn.
func ConnectConfig(ctx context.Context, cfg *ConnConfig) (*Conn, error) {
	c, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: connect config: %w", err)
	}
	return newConn(c), nil
}

// NewPool opens a connection pool using connString (a keyword/value or URL DSN,
// which may include pool_* settings). Any opts are applied on top of the parsed
// configuration. The caller must Close the returned Pool.
func NewPool(ctx context.Context, connString string, opts ...PoolOption) (*Pool, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("postgres: new pool: parse config: %w", err)
	}
	for _, o := range opts {
		if err := o(cfg); err != nil {
			return nil, fmt.Errorf("postgres: new pool: %w", err)
		}
	}
	if err := checkPoolConfig(cfg); err != nil {
		return nil, err
	}
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: new pool: %w", err)
	}
	return &Pool{raw: p}, nil
}

// NewPoolConfig opens a connection pool using cfg (from ParsePoolConfig). Use it
// when you need full control over the configuration. The caller must Close the
// returned Pool.
func NewPoolConfig(ctx context.Context, cfg *PoolConfig) (*Pool, error) {
	if err := checkPoolConfig(cfg); err != nil {
		return nil, err
	}
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: new pool: %w", err)
	}
	return &Pool{raw: p}, nil
}

// checkPoolConfig validates a pool configuration before it is used to build a pool,
// catching a contradictory MinConns/MaxConns pairing with a clear error rather than
// letting the pool churn trying to satisfy it.
func checkPoolConfig(cfg *PoolConfig) error {
	if cfg == nil {
		return fmt.Errorf("postgres: new pool: config is nil")
	}
	if cfg.MinConns > cfg.MaxConns {
		return fmt.Errorf("postgres: new pool: MinConns (%d) > MaxConns (%d)", cfg.MinConns, cfg.MaxConns)
	}
	return nil
}
