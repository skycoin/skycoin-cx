package main

import (
	"time"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// coreImageClockHost answers the wall clock command and no other. The host of
// t2-cx-library-hostabilive is too large for a microcontroller.
type coreImageClockHost struct{}

// CommandHostRun answers command in place. It never ends the program.
func (coreImageClockHost) CommandHostRun(command hostabi.Command, bufferMemory []byte) bool {
	if command.CommandTypeOf() == hostabi.CommandTypeClockWallNanosecondsRead {
		command.CommandFieldSet(hostabi.ClockWallNanosecondsReadNanosecondsOffset, time.Now().UnixNano())
	} else {
		command.CommandErrorSet(hostabi.CommandErrorUnsupported)
	}
	return true
}
