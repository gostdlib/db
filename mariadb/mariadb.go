// Package mariadb is a brand alias for github.com/gostdlib/db/mysql. MariaDB speaks
// the MySQL wire protocol and uses the same driver and dialect, so this package
// simply re-exports the mysql constructors and config under the MariaDB name. Use
// whichever name fits your project; both open the same *sqldb.DB.
package mariadb

import (
	"github.com/gostdlib/db/mysql"
)

// Config is the driver's DSN configuration (re-exported from mysql).
type Config = mysql.Config

// These re-export the mysql adapter's entry points unchanged.
var (
	// Open opens a MariaDB (or MySQL) pool from a DSN.
	Open = mysql.Open
	// OpenConfig opens a pool from a Config.
	OpenConfig = mysql.OpenConfig
	// ParseConfig parses a DSN into a Config.
	ParseConfig = mysql.ParseConfig
	// NewConfig returns a Config with the driver's default values.
	NewConfig = mysql.NewConfig
	// Dialect returns the MySQL/MariaDB dialect for a standalone sqldb.Builder.
	Dialect = mysql.Dialect
)
