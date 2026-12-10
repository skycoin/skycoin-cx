package main

// CXTokenKind is the lexical class of a CX token.
type CXTokenKind int

// The CX token kinds. CXTokenSemicolon covers both written and newline
// inserted semicolons, as in Go.
const (
	CXTokenEnd CXTokenKind = iota
	CXTokenIdent
	CXTokenNumber
	CXTokenString
	CXTokenPunctuation
	CXTokenSemicolon
)
