package main

import (
	"go/types"
)

// referenceTypes are the types of a package bound as object references.
type referenceTypes map[*types.TypeName]bool
