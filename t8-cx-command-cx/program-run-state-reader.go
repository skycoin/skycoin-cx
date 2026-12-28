package cx

import (
	"sync/atomic"

	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
)

// ProgramRunStateReader reads what one run of ProgramRun does, from any
// goroutine and at any time. Its zero value is ready for one run.
type ProgramRunStateReader struct {
	programRunStateReaderState atomic.Pointer[runstate.CxRunState]
}

// ProgramRunStateReaderCodeRead returns what the run does now, see docs/RunState.md.
// It is CxRunStateCodeNotStarted until the program is compiled.
func (reader *ProgramRunStateReader) ProgramRunStateReaderCodeRead() runstate.CxRunStateCode {
	state := reader.programRunStateReaderState.Load()
	if state == nil {
		return runstate.CxRunStateCodeNotStarted
	}
	return state.CxRunStateCodeRead()
}

// programRunStateReaderStart gives the reader the state of its run.
func (reader *ProgramRunStateReader) programRunStateReaderStart(state *runstate.CxRunState) {
	state.CxRunStateShortCommandsShow()
	reader.programRunStateReaderState.Store(state)
}
