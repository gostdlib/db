// Package mysql is a thin adapter that opens MySQL and MariaDB databases through
// the safe, generic github.com/gostdlib/db/sqldb wrapper. It registers the
// go-sql-driver/mysql driver, supplies the MySQL/MariaDB dialect (? placeholders,
// backtick-quoted identifiers), and re-exports the driver's DSN config — so callers
// never import the driver and every query goes through a safe.Query.
//
// All the connection and query types live in sqldb: Open returns a *sqldb.DB, whose
// Builder is preconfigured for MySQL.
//
//	db, err := mysql.Open("user:pass@tcp(host:3306)/db?parseTime=true")
//	if err != nil {
//		// handle
//	}
//	defer db.Close()
//	rows, err := db.Query(ctx, safe.NewSafe("SELECT id FROM users WHERE active = ?"), true)
package mysql

import (
	driver "github.com/go-sql-driver/mysql"
	"github.com/gostdlib/db/sqldb"
)

// dialect is the MySQL/MariaDB SQL dialect: ? placeholders and backtick-quoted
// identifiers.
var dialect = sqldb.NewDialect(sqldb.QuestionMark, sqldb.BacktickIdent)

// Dialect returns the MySQL/MariaDB dialect, for building a standalone
// sqldb.Builder with sqldb.NewBuilder.
func Dialect() sqldb.Dialect { return dialect }

// Config is the driver's DSN configuration, re-exported so callers build it without
// importing the driver. Build one with ParseConfig or NewConfig.
type Config = driver.Config

// ParseConfig parses a DSN into a Config.
func ParseConfig(dsn string) (*Config, error) {
	return driver.ParseDSN(dsn)
}

// NewConfig returns a Config with the driver's default values, ready to be
// customized before OpenConfig.
func NewConfig() *Config {
	return driver.NewConfig()
}

// Open opens a MySQL or MariaDB pool from a DSN, for example
// "user:pass@tcp(host:3306)/db?parseTime=true". The DSN is connection config, not
// SQL, so it is not a safe.Query.
func Open(dsn string) (*sqldb.DB, error) {
	return sqldb.Open("mysql", dsn, dialect)
}

// OpenConfig opens a MySQL or MariaDB pool from a Config, giving full control over
// TLS, collation, timeouts, and the like.
func OpenConfig(cfg *Config) (*sqldb.DB, error) {
	connector, err := driver.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	return sqldb.OpenConnector(connector, dialect)
}
