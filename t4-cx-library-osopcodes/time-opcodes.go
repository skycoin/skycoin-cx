//go:build !nocxos

package osopcodes

import (
	"time"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// VIOLATION HOST-107: T, reads the clock of the host.
// It needs the new command cx-host-abi.clock-wall_nanoseconds-read.
func makeTimestamp() int64 {
	return time.Now().UnixNano() / (int64(time.Millisecond) / int64(time.Nanosecond))
}

// OpTimeUnixMilli reads the host clock for the clock library, discouraged as it
// breaks self-containment. Pass the time in as an argument instead.
func OpTimeUnixMilli(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, makeTimestamp())
}

// OpTimeUnixNano reads the host clock for the clock library, discouraged as it
// breaks self-containment. Pass the time in as an argument instead.
// VIOLATION HOST-108: T, reads the clock of the host.
// It needs the new command cx-host-abi.clock-wall_nanoseconds-read.
func OpTimeUnixNano(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, time.Now().UnixNano())
}

// OpTimeSleep waits on the host clock for the clock library, discouraged as it
// breaks self-containment. Count steps or net.Update batches instead.
// VIOLATION HOST-109: T, sleeps in the process of the host.
// It needs the new command cx-host-abi.clock-monotonic_nanoseconds-wait.
func OpTimeSleep(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	time.Sleep(time.Duration(inputs[0].I32Get(prgrm)) * time.Millisecond)
}
