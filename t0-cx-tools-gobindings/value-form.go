package main

// valueForm is how a value crosses between CX and Go.
type valueForm int

const (
	valueFormScalar valueForm = iota
	valueFormString
	valueFormError
	valueFormSlice
	// valueFormReference is a Go object that stays in the object reference
	// table of t5-cx-library-gostd, which CX holds as an i32 reference.
	valueFormReference
)
