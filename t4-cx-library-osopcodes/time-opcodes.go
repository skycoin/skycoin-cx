//go:build !nocxos

package osopcodes

import (
	"time"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// OpTimeUnixMilli reads the host clock for the clock library, discouraged as it
// breaks self-containment. Pass the time in as an argument instead.
func OpTimeUnixMilli(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, prgrm.ProgramHostNumberRead(hostabi.CommandTypeClockWallNanosecondsRead)/int64(time.Millisecond))
}

// OpTimeUnixNano reads the host clock for the clock library, discouraged as it
// breaks self-containment. Pass the time in as an argument instead.
func OpTimeUnixNano(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, prgrm.ProgramHostNumberRead(hostabi.CommandTypeClockWallNanosecondsRead))
}

// OpTimeSleep waits on the host clock for the clock library, discouraged as it
// breaks self-containment. Count steps or net.Update batches instead.
// VIOLATION HOST-109: T, sleeps in the process of the host.
// It needs the new command cx-host-abi.clock-monotonic_nanoseconds-wait.
func OpTimeSleep(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	time.Sleep(time.Duration(inputs[0].I32Get(prgrm)) * time.Millisecond)
}
