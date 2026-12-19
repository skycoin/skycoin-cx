package main

import (
	"go/types"
)

// bindingTypeForms are the forms the package line of a package gives Go
// types that have no CX type of their own.
type bindingTypeForms struct {
	// FormsReferences are the types bound as object references.
	FormsReferences map[*types.TypeName]bool
	// FormsAnyHeldI32 is true when the package line has any=i32, so an any
	// of the package holds a CX i32, as the values of a list.List.
	FormsAnyHeldI32 bool
	// FormsImportPath is the package, which picks the test samples of an
	// interface bound as an object reference, such as fnv.New32a for a
	// hash.Hash32 of hash/fnv.
	FormsImportPath string
}
