package main

// NameReferenceToken is an identifier or a bracket of a source file, the
// tokens that locate a name and the function around it.
type NameReferenceToken struct {
	Text   CXTokenText
	Line   int
	Column int
}
