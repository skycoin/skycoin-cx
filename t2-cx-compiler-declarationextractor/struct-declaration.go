package declarationextractor

import (
	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader"
)

type StructDeclaration struct {
	PackageName     string                       // name of package
	FileName        packageloader.SourceFileName // name of file
	StartOffset     int                          // offset with in the file starting from 'type'
	SizeBytes       int                          // length of entire declaration i.e. 'type [name] [type]'
	LineSourceIndex int                          // line number of declaration
	StructName      string                       // name of struct being declared
	// VIOLATION: pointer at rest; becomes StructFieldGid in phase 3.
	StructFields []*StructField // array of fields
}
