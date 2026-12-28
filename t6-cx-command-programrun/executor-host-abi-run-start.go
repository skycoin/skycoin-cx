package programrun

import (
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	hostabilive "github.com/skycoin/skycoin-cx/t2-cx-library-hostabilive"
	// GCREACH: t3-cx-core-ast owns the heap and the GC roots. Only the host ABI
	// of the program is set here, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// executorHostAbiRunStart gives prgrm a host ABI of its own that a live host
// answers. Another host of the same commands takes its place here.
func executorHostAbiRunStart(prgrm *ast.CXProgram) {
	prgrm.ProgramHostAbi = hostabi.ProgramStateMake(hostabilive.LiveHostMake(), executorHostAbiBufferMemoryStart(prgrm))
}

// executorHostAbiBufferMemoryStart returns the address of
// cx_host_abi.buffer_memory, 0 for a program that does not import the package.
func executorHostAbiBufferMemoryStart(prgrm *ast.CXProgram) uint32 {
	packageName, packageFound := prgrm.CXProgramNameFind(hostabi.PackageNameText)
	globalName, globalFound := prgrm.CXProgramNameFind(hostabi.BufferMemoryNameText)
	if !packageFound || !globalFound {
		return 0
	}
	hostAbiPackage, err := prgrm.PackageGet(packageName)
	if err != nil {
		return 0
	}
	global, err := hostAbiPackage.GlobalGet(prgrm, globalName)
	if err != nil {
		return 0
	}
	return uint32(global.OffsetGet(prgrm))
}
