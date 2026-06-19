// Package safe is a package for creating safety wrappers around database packages.
// It allows recognition of safe queries generated from string constants or via query sanitizers. Other
// queries are labelled unsafe allowing greater scrutiny that user input was not used to make them.
// This package is not specific to any database package.
package safe

import (
	isafe "github.com/gostdlib/db/internal/safe"
)

// Query is a type that represents a query.
type Query = isafe.Query

// strConst is a type that cannot be created outside the package.  The only way to satisfy this type
// is to pass a string constant or use NewUnsafe().
type strConst string

// String implements fmt.Stringer.
func (s strConst) String() string {
	return string(s)
}

func (s strConst) private() {}

// NewSafe creates a new safe Query from a string constant. Because the parameter type is
// unexported, external callers can only pass an (untyped) string constant — not a string
// variable — so this is the only way to create a safe Query. Passing a string variable or a
// non-string value is a compile-time error.
func NewSafe(s strConst) Query {
	return isafe.NewSafe(s.String())
}

// NewUnsafe creates a new Query from a string. Only use this if you are building a query from
// non-user input. Otherwise, use a query builder such as sqlitex.Builder to build a safe query
// that incorporates user input.
func NewUnsafe(s string) Query {
	return isafe.NewUnsafe(s)
}
