// Package runstate holds the state of one run of a CX program, see
// docs/RunState.md. The old loop and the vm of a run share one CxRunState.
package runstate

import (
	"github.com/skycoin/skycoin-cx/t1-cx-core-cipherstate"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// CxRunState owns every manager of one run. Its zero value is ready.
type CxRunState struct {
	// CxRunStateNetSource says where the net library takes its batches from.
	CxRunStateNetSource NetSource
	HashStateMng        cipherstate.HashStateMng
	// CxRunStateLibraries holds the state struct of each system library that
	// core cannot name, by library number. The library makes it at first use.
	// An entry is nil until then.
	CxRunStateLibraries [opcodetable.LibraryCount]LibraryState
	// CxRunStatePackages is the same for the packages without a library number.
	CxRunStatePackages [PackageCodeCount]LibraryState
}
