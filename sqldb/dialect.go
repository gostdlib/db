package sqldb

import (
	"fmt"
	"strconv"
	"strings"
)

// Dialect describes the database-specific placeholder and identifier-quoting rules
// the query Builder needs. Each database adapter package (for example,
// github.com/gostdlib/db/mysql) provides one, usually built with NewDialect from
// the helpers in this file.
type Dialect interface {
	// Placeholder returns the bind token for the n-th bound value, where n is
	// 1-based (MySQL returns "?"; PostgreSQL returns "$1", "$2", ...).
	Placeholder(n int) string
	// QuoteIdent escapes raw so that any content becomes a single, inert SQL
	// identifier. It returns an error if raw cannot be represented as a safe
	// identifier.
	QuoteIdent(raw string) (string, error)
}

// NewDialect returns a Dialect from a placeholder function and an identifier-quoting
// function. Adapters compose it from the helpers below, for example:
//
//	var dialect = sqldb.NewDialect(sqldb.QuestionMark, sqldb.BacktickIdent)
func NewDialect(placeholder func(n int) string, quoteIdent func(raw string) (string, error)) Dialect {
	return dialectFuncs{placeholder: placeholder, quoteIdent: quoteIdent}
}

type dialectFuncs struct {
	placeholder func(n int) string
	quoteIdent  func(raw string) (string, error)
}

func (d dialectFuncs) Placeholder(n int) string              { return d.placeholder(n) }
func (d dialectFuncs) QuoteIdent(raw string) (string, error) { return d.quoteIdent(raw) }

// QuestionMark is a Placeholder function that returns "?" for every argument, as
// used by MySQL, MariaDB, and SQLite.
func QuestionMark(n int) string { return "?" }

// DollarN is a Placeholder function that returns "$1", "$2", ..., as used by
// PostgreSQL.
func DollarN(n int) string { return "$" + strconv.Itoa(n) }

// BacktickIdent is a QuoteIdent function that wraps an identifier in backticks and
// doubles any embedded backtick, as used by MySQL and MariaDB. An empty identifier
// or one containing a NUL byte is rejected.
func BacktickIdent(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("identifier is empty")
	}
	if strings.IndexByte(raw, 0) >= 0 {
		return "", fmt.Errorf("identifier contains a NUL byte")
	}
	return "`" + strings.ReplaceAll(raw, "`", "``") + "`", nil
}

// DoubleQuoteIdent is a QuoteIdent function that wraps an identifier in double
// quotes and doubles any embedded double quote, as used by PostgreSQL, SQLite, and
// any database in ANSI_QUOTES mode. An empty identifier or one containing a NUL byte
// is rejected.
func DoubleQuoteIdent(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("identifier is empty")
	}
	if strings.IndexByte(raw, 0) >= 0 {
		return "", fmt.Errorf("identifier contains a NUL byte")
	}
	return `"` + strings.ReplaceAll(raw, `"`, `""`) + `"`, nil
}
