package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ConnConfig is the configuration for a single connection. Build one with
// ParseConfig, then adjust it before calling ConnectConfig.
type ConnConfig = pgx.ConnConfig

// PoolConfig is the configuration for a Pool. Build one with ParsePoolConfig, then
// adjust it before calling NewPoolConfig.
type PoolConfig = pgxpool.Config

// ParseConfig builds a ConnConfig from a connection string (a keyword/value or URL
// DSN). The string is a DSN, not SQL, so it is not a safe.Query.
func ParseConfig(connString string) (*ConnConfig, error) {
	cfg, err := pgx.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("postgres: parse config: %w", err)
	}
	return cfg, nil
}

// ParsePoolConfig builds a PoolConfig from a connection string. It accepts the
// same DSN as ParseConfig plus pool_* settings (such as pool_max_conns). The
// string is a DSN, not SQL, so it is not a safe.Query.
func ParsePoolConfig(connString string) (*PoolConfig, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("postgres: parse pool config: %w", err)
	}
	return cfg, nil
}

// PoolOption configures a Pool built by NewPool. All options are optional; an unset
// knob keeps the value parsed from the connection string. Options are applied to the
// parsed PoolConfig in order, so a later option overrides an earlier one.
//
// Options are the pgx-free way to set the common pool knobs and hooks. For full
// control, use ParsePoolConfig and NewPoolConfig directly.
type PoolOption func(*PoolConfig) error

// WithMaxConns sets the maximum number of connections in the pool. n must be
// greater than zero.
func WithMaxConns(n int32) PoolOption {
	return func(c *PoolConfig) error {
		if n <= 0 {
			return fmt.Errorf("postgres: WithMaxConns(%d): must be > 0", n)
		}
		c.MaxConns = n
		return nil
	}
}

// WithMinConns sets the minimum number of idle connections the pool tries to
// maintain. n must be zero or greater, and must not exceed the effective MaxConns
// (which defaults to max(4, NumCPU) when unset); NewPool and NewPoolConfig reject a
// configuration where MinConns > MaxConns.
func WithMinConns(n int32) PoolOption {
	return func(c *PoolConfig) error {
		if n < 0 {
			return fmt.Errorf("postgres: WithMinConns(%d): must be >= 0", n)
		}
		c.MinConns = n
		return nil
	}
}

// WithAfterConnect registers fn to run on each new connection before it enters the
// pool. It is the place to register custom types via Conn.TypeMap so every pooled
// connection has them. fn receives a *Conn, so no pgx import is needed.
func WithAfterConnect(fn func(context.Context, *Conn) error) PoolOption {
	return func(c *PoolConfig) error {
		if fn == nil {
			return fmt.Errorf("postgres: WithAfterConnect: fn is nil")
		}
		c.AfterConnect = func(ctx context.Context, pg *pgx.Conn) error {
			return fn(ctx, newConn(pg))
		}
		return nil
	}
}
