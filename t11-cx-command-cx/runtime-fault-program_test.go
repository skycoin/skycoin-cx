package cx

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// runtimeFaultProgram is a program that ends with one class of runtime
// fault, the exit code it gives and the -heap-max it runs with, 0 for the default.
type runtimeFaultProgram struct {
	name     string
	source   string
	exitCode int
	heapCap  valuetypes.Pointer
}
