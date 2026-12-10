package main

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-tools-testrunner"
)

// compoundType is a type made of pointers, slices, arrays and structs, a
// body that sets the result r of a function to a value of it, a statement
// that prints the value v, and the line the statement prints.
type compoundType struct {
	compoundTypeName          valuetypes.CXTypeName
	compoundTypeValueBody     cxSourceText
	compoundTypeShowStatement cxSourceText
	compoundTypeWantLine      testrunner.OutputMatchText
}
