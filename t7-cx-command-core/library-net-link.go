//go:build cxcorelibrarynet

package main

import (
	"fmt"
	"os"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-core-networkbatch"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-library-netopcodes"
)

// coreNetReplayEnv names the replay record a built program runs its net
// library from, since a built program takes no cx flags. See
// docs/Networking.md.
const coreNetReplayEnv = "CX_NET_REPLAY"

// coreLibraryNetLinked says that the net library is linked into this core.
const coreLibraryNetLinked = true

// The net library is linked into this core, see coreLibraryRegisters.
func init() {
	coreLibraryRegisters = append(coreLibraryRegisters, netopcodes.PackageRegister)
}

// coreNetSourceSet lets prgrm replay the record CX_NET_REPLAY names. It
// returns a problem when that is not a valid host path.
func coreNetSourceSet(prgrm *ast.CXProgram) string {
	recordPathText := os.Getenv(coreNetReplayEnv)
	if recordPathText == "" {
		return ""
	}
	recordFile, err := hostpath.NetReplayRecordFileNew(recordPathText)
	if err != nil {
		return fmt.Sprintf("%s: %v", coreNetReplayEnv, err)
	}
	prgrm.CxRunState.CxRunStateNetSource = networkbatch.NetSource{NetSourceMode: networkbatch.NetModeReplay, NetSourceRecordFile: recordFile}
	return ""
}

// coreOpcodeDispatchNet runs an opcode of the net library.
func coreOpcodeDispatchNet(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return netopcodes.NetOpcodeDispatch(prgrm, code, inputs, outputs)
}
