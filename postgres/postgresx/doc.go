// Package postgresx provides convenience helpers for github.com/gostdlib/db/postgres:
// a [Builder] for assembling injection-safe dynamic SQL, and transaction and
// connection helpers (InTx, InTxOptions, WithConn) plus uniform Execute/Query entry
// points.
//
// It is the Postgres analogue of github.com/gostdlib/db/sqlite/sqlitex. The Builder
// emits Postgres-style $1, $2, ... placeholders; everything else mirrors the
// sqlitex API.
package postgresx
