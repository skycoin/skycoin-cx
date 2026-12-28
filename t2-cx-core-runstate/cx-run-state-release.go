package runstate

import "github.com/skycoin/skycoin-cx/t1-cx-core-cipherstate"

// CxRunStateRelease releases what the managers of a run hold. A run that a
// failed check ended calls it, see docs/RunState.md.
func (state *CxRunState) CxRunStateRelease() {
	for index, library := range state.CxRunStateLibraries {
		if library != nil {
			library.LibraryStateRelease()
			state.CxRunStateLibraries[index] = nil
		}
	}
	state.HashStateMng = cipherstate.HashStateMng{}
}
