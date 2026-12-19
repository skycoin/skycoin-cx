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
	// valueFormAnyHeldI32 is a Go any of a package line with any=i32, which
	// holds a CX i32 as a Go int32.
	valueFormAnyHeldI32
)
