package sqldb

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

// Open opens a database pool using the registered driver named driverName and a
// DSN. The dialect d determines the placeholder and identifier syntax used by the
// Builder. The DSN is connection configuration, not SQL, so it is not a safe.Query.
//
// Adapter packages call Open with their driver name and dialect; users call the
// adapter's constructor (for example, mysql.Open) and never name the driver.
func Open(driverName, dsn string, d Dialect) (*DB, error) {
	if d == nil {
		return nil, fmt.Errorf("sqldb: Open: dialect is nil")
	}
	raw, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("sqldb: open: %w", err)
	}
	return &DB{raw: raw, dialect: d}, nil
}

// OpenConnector opens a database pool from a driver.Connector (for example, one
// built by an adapter from a typed config). The dialect d determines the Builder
// syntax.
func OpenConnector(connector driver.Connector, d Dialect) (*DB, error) {
	if d == nil {
		return nil, fmt.Errorf("sqldb: OpenConnector: dialect is nil")
	}
	return &DB{raw: sql.OpenDB(connector), dialect: d}, nil
}
