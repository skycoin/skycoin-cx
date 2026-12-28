//go:build !cxcore || cxcorelibrarynet

package programrun

import (
	"github.com/skycoin/skycoin-cx/t1-cx-core-networkbatch"
	// GCREACH: t3-cx-core-ast owns the heap and the GC roots. Only the net library
	// of the program is set here, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// executorNetRunStart gives prgrm a net library of its own, started in
// networkbatch.NetRunMode.
func executorNetRunStart(prgrm *ast.CXProgram) error {
	var err error
	prgrm.ProgramNet, err = networkbatch.NetRunStart(networkbatch.NetRunMode, networkbatch.NetRunRecordPath)
	return err
}

// executorNetRunStop closes the sockets the run of prgrm left open.
func executorNetRunStop(prgrm *ast.CXProgram) {
	if prgrm.ProgramNet != nil {
		prgrm.ProgramNet.NetRunStop()
	}
}
