# DB

This provides a set of packages for dealing with common datastores in a manner that provides safety against SQL injection attacks.

In the world of AI, I'd hope that security reviews would catch these types of errors. But AI has a high cost for looking for these types of errors. Where as the impossibility of allowing the error in the first place is signficantly cheaper.

While there are lots of packages that provide various versions of safety scrubbing, these are not built in to most packages allowing AI or a human programmer to use the package as is. This always means there is an accidental path to injection.

## Package safe

`github.com/gostdlib/db/safe` is the database-agnostic trust layer. Its central type is
`safe.Query` — a query string that is tagged as either *safe* or *unsafe*, so review tooling
(and humans) can tell at a glance whether user input could have influenced it.

There are exactly two ways to construct one directly:

```go
import "github.com/gostdlib/db/safe"

// NewSafe accepts ONLY a compile-time string constant. Passing a string variable
// is a compile error, so a runtime/attacker value can never become a "safe" query
// through this door.
q := safe.NewSafe("SELECT name FROM users WHERE active = 1")
q.IsSafe() // true

// NewUnsafe accepts any string. Use it only for SQL you built from non-user input;
// it is deliberately tagged unsafe so it stands out in review.
q := safe.NewUnsafe(someRuntimeString)
q.IsSafe() // false
```

When you need to build a query *dynamically from user input* and still end up with a safe
query, you don't reach for `NewUnsafe` — you use a **query builder** provided by the
database package (for SQLite, that's `sqlitex.NewBuilder`, below). The builder binds values
as parameters and quote-escapes identifiers, so the assembled `safe.Query` reports
`IsSafe() == true` by construction.

## Package sqlite

`github.com/gostdlib/db/sqlite` is a pure-Go SQLite driver, and
`github.com/gostdlib/db/sqlite/sqlitex` adds helpers — including the injection-safe query
builder. Every function that runs SQL takes a `safe.Query`, so an unchecked string can't be
executed by accident.

### Opening a connection and running constant SQL

```go
import (
	"github.com/gostdlib/db/safe"
	"github.com/gostdlib/db/sqlite"
	"github.com/gostdlib/db/sqlite/sqlitex"
)

conn, err := sqlite.OpenConn("file:app.db", 0)
if err != nil {
	return err
}
defer conn.Close()

// A constant schema statement is a safe.NewSafe.
err = sqlitex.ExecScript(conn, safe.NewSafe(
	"CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, name TEXT, age INTEGER);",
))
```

### Building a query from user input

`sqlitex.NewBuilder` returns a fluent `*Builder`. Each method has a specific role, and that
is what makes the result safe:

- `Add(constSQL)` — appends developer-controlled SQL. The parameter only accepts a
  **string constant**, so a runtime value won't compile here.
- `Value(v)` / `Values(v...)` / `In(v...)` — **binds** the value(s) as parameters. They are
  never inlined into the SQL text, so `'; DROP TABLE users;--` is just data.
- `Ident(name)` — quote-escapes a user-supplied table/column name and screens it against a
  deny list.
- `Keyword(value, allowed...)` — emits one of the trusted `allowed` constants chosen by
  `value`; it never echoes `value` itself (for things like `ASC`/`DESC` that can't be bound).

```go
// A user-driven search: dynamic sort column (from an allow-list you control),
// a bound filter value, and a whitelisted sort direction.
b := sqlitex.NewBuilder()
b.Add("SELECT id, name FROM users WHERE name = ").Value(userName).
	Add(" ORDER BY ").Ident(sortColumn).
	Add(" ").Keyword(direction, "ASC", "DESC")

q, args, err := b.Build()
if err != nil {
	// e.g. sortColumn was rejected by the deny list, or direction was neither ASC nor DESC.
	return err
}
// q.IsSafe() == true

var ids []int64
err = sqlitex.Execute(conn, q, &sqlitex.ExecOptions{
	Args: args,
	ResultFunc: func(stmt *sqlite.Stmt) error {
		ids = append(ids, stmt.ColumnInt64(0))
		return nil
	},
})
```

`userName` here can be anything — `Robert'); DROP TABLE users;--` is bound as a parameter and
stored verbatim; the table is never dropped.

### `IN (...)` lists

`In` generates one placeholder per value and binds each:

```go
ids := []any{1, 2, 3}

b := sqlitex.NewBuilder()
b.Add("DELETE FROM users WHERE id").In(ids...) // => "... id IN (?, ?, ?)"

q, args, err := b.Build()
// Calling In with no values is reported as an error by Build (an empty "IN ()" is invalid SQL).
```

### Inserting with bound values

```go
b := sqlitex.NewBuilder()
b.Add("INSERT INTO users (name, age) VALUES (").Value(name).Add(", ").Value(age).Add(")")

q, args, err := b.Build()
if err != nil {
	return err
}
if err := sqlitex.Execute(conn, q, &sqlitex.ExecOptions{Args: args}); err != nil {
	return err
}
```

### Tuning identifier screening

Identifiers are always quote-escaped. On top of that, `Ident` screens the raw name against a
deny list (default: rejects names that are exactly a dangerous keyword such as `DROP`, and
names containing tokens like `;` or `--`). You can change that per builder:

```go
// Rely on quote-escaping alone (still rejects NUL bytes):
b := sqlitex.NewBuilder(sqlitex.WithoutDenyList())

// Supply your own deny list (substring tokens, exact-match keywords):
b := sqlitex.NewBuilder(sqlitex.WithDenyList(
	[]string{";", "--"},
	[]string{"DROP", "ATTACH", "DETACH"},
))
```

## Dependencies

This package is MIT licensed, however it has dependencies that are:

github.com/zombiezen/go-sqlite - ISC
modernc.org/sqlite - ISC

Licenses are retained in relevant source code.
