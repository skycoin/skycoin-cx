package main

// CXToken is one token with its 1-based line and byte column.
type CXToken struct {
	Kind   CXTokenKind
	Text   CXTokenText
	Line   int
	Column int
}
