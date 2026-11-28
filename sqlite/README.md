# `github.com/gostdlib/db/sqlite`

This package provides a low-level, CGo-free Go interface to [SQLite 3][], built on
[`modernc.org/sqlite`][]. Its companion package `github.com/gostdlib/db/sqlite/sqlitex` adds
execution helpers, pools, transactions and an injection-safe query builder.

It is a fork of `zombiezen.com/go/sqlite` (itself a fork of `crawshaw.io/sqlite`). The fork
keeps the upstream feature set but changes the API so that **SQL can only be executed through
a [`safe.Query`][safe]**, and adds `sqlitex.Builder` for assembling safe queries from user input.
See [Differences from upstream](#differences-from-upstream).

This package deliberately does not provide a `database/sql` driver.
See [David Crawshaw's rationale][] for an in-depth explanation.

[David Crawshaw's rationale]: https://crawshaw.io/blog/go-and-sqlite
[`modernc.org/sqlite`]: https://pkg.go.dev/modernc.org/sqlite
[SQLite 3]: https://sqlite.org/
[safe]: https://pkg.go.dev/github.com/gostdlib/db/safe

## Differences from upstream

### Every SQL entry point takes a `safe.Query`

Upstream accepts SQL as a plain `string`, so nothing stops a caller from concatenating user
input into a query. In this fork, every function that prepares or runs SQL takes a
`safe.Query` instead:

| Package   | Functions |
|-----------|-----------|
| `sqlite`  | `Conn.Prep`, `Conn.Prepare`, `Conn.PrepareTransient` |
| `sqlitex` | `Exec`, `Execute`, `ExecTransient`, `ExecuteTransient`, `ExecScript`, `ExecuteScript` |

A `safe.Query` is a query string tagged as either *safe* or *unsafe* (`q.IsSafe()`). There are
three ways to get one:

- `safe.NewSafe(constSQL)` — accepts **only a compile-time string constant**. Passing a string
  variable is a compile error, so runtime input can never become a "safe" query this way.
- `sqlitex.Builder` — builds a safe query that incorporates user input by binding values as
  parameters and quote-escaping identifiers (see below).
- `safe.NewUnsafe(s)` — accepts any string and tags it unsafe. It exists for SQL built from
  non-user input; the call is deliberately conspicuous so it stands out in review.

Unsafe queries still execute — the tag is for review tooling and humans, not a runtime gate.

The `*FS` variants (`ExecuteFS`, `ExecuteTransientFS`, `ExecuteScriptFS`, `PrepareTransientFS`)
still take a filename and read SQL from an `fs.FS`; the file contents are wrapped with
`safe.NewUnsafe` internally. Internal helpers that must format SQL (savepoint names,
`sqlitemigration` migration scripts, the `shell` REPL) likewise use `safe.NewUnsafe`.

### `sqlitex.Builder`

`sqlitex.NewBuilder` returns a fluent, single-use `*Builder` (not safe for concurrent use).
Each method has a fixed role, which is what makes the result safe:

- `Add(constSQL)` — appends developer-controlled SQL verbatim. The parameter only accepts a
  **string constant**; `b.Add("ORDER BY " + dir)` does not compile.
- `Value(v)` / `Values(v...)` — appends `?` placeholders and **binds** the values. Values are
  never inlined into the SQL text.
- `In(v...)` — appends ` IN (?, ?, ...)` and binds each value. An empty list is reported as an
  error by `Build`, since `IN ()` is not valid SQL.
- `Ident(name)` — appends `name` as a double-quoted, quote-escaped SQLite identifier after
  screening it against a deny list. Empty names and names containing NUL are rejected.
  Schema-qualified names (`main.users`) need one `Ident` call per part.
- `Keyword(value, allowed...)` — appends whichever constant in `allowed` matches `value`
  case-insensitively (for things like `ASC`/`DESC` that cannot be bound). It never echoes
  `value` itself.
- `Build()` — returns the `safe.Query` (with `IsSafe() == true`), the ordered bound arguments,
  and the first error from any step.

```go
b := sqlitex.NewBuilder()
b.Add("SELECT id, name FROM users WHERE name = ").Value(userName).
	Add(" ORDER BY ").Ident(sortColumn).
	Add(" ").Keyword(direction, "ASC", "DESC")

q, args, err := b.Build()
if err != nil {
	// e.g. sortColumn hit the deny list, or direction was neither ASC nor DESC.
	return err
}

var ids []int64
err = sqlitex.Execute(conn, q, &sqlitex.ExecOptions{
	Args: args,
	ResultFunc: func(stmt *sqlite.Stmt) error {
		ids = append(ids, stmt.ColumnInt64(0))
		return nil
	},
})
```

`userName` can be anything — `Robert'); DROP TABLE users;--` is bound as a parameter and
stored verbatim.

#### Identifier deny list

Identifiers are always quote-escaped. By default `Ident` also rejects names that exactly match a
dangerous keyword (such as `DROP`) or that contain tokens such as `;` or `--`. This can be
changed per builder:

```go
// Rely on quote-escaping alone (NUL bytes are still rejected).
b := sqlitex.NewBuilder(sqlitex.WithoutDenyList())

// Supply your own deny list: substring tokens, exact-match keywords.
b := sqlitex.NewBuilder(sqlitex.WithDenyList(
	[]string{";", "--"},
	[]string{"DROP", "ATTACH", "DETACH"},
))
```

### Removed from upstream

- The `zombiezen-sqlite-migrate` `go fix`-style tool for migrating from `crawshaw.io/sqlite`
  is not included.

## Features

- Full SQLite functionality via `modernc.org/sqlite`,
  an automatically generated translation of the original C source code of SQLite into Go
- Builds with `CGO_ENABLED=0`, allowing cross-compiling and data race detection
- Injection-safe query construction via `safe.Query` and `sqlitex.Builder`
- Access to SQLite-specific features like blob I/O (`Conn.OpenBlob`) and user-defined
  functions (`Conn.CreateFunction`)
- Connection pooling (`sqlitex.Pool`), transactions and savepoints (`sqlitex.Transaction`,
  `sqlitex.Save`)
- A simple schema migration package (`sqlitemigration`)
- Running embedded SQL files via `embed` (`sqlitex.ExecuteScriptFS` and friends)
- A simple REPL for debugging (`shell`)

## Install

```shell
go get github.com/gostdlib/db
```

While this library does not use CGo,
make sure that you are building for one of the [supported architectures][].

[supported architectures]: https://pkg.go.dev/modernc.org/sqlite#hdr-Supported_platforms_and_architectures

## Getting Started

```go
import (
	"fmt"

	"github.com/gostdlib/db/safe"
	"github.com/gostdlib/db/sqlite"
	"github.com/gostdlib/db/sqlite/sqlitex"
)

// ...

// Open an in-memory database.
conn, err := sqlite.OpenConn(":memory:", sqlite.OpenReadWrite)
if err != nil {
	return err
}
defer conn.Close()

// Execute a constant query.
err = sqlitex.ExecuteTransient(conn, safe.NewSafe("SELECT 'hello, world';"), &sqlitex.ExecOptions{
	ResultFunc: func(stmt *sqlite.Stmt) error {
		fmt.Println(stmt.ColumnText(0))
		return nil
	},
})
if err != nil {
	return err
}
```

For more, see the package examples and the [reference docs][].

[reference docs]: https://pkg.go.dev/github.com/gostdlib/db/sqlite

## License

[ISC](LICENSE). Original code copyright Roxy Light and David Crawshaw; see the source files
for per-file notices.
