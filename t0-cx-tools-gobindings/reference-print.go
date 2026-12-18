package main

// referencePrint is how the test prints an object reference: the CX type
// of what it prints, and the CX and Go expressions of it, with %s for the
// variable.
type referencePrint struct {
	PrintCXType       string
	PrintCXExpression string
	PrintGoExpression string
}
