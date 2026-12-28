package vm

import (
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// clockWaitRun runs the wait command, with its operands after it, and stops
// with StopTimeWait while the host still waits. A replay goes on at once.
func (machine *Machine) clockWaitRun(state *hostabi.ProgramState, in *ir.Instr, operands []ir.Instr) Stop {
	machine.machineResumePc += in.InstrN
	if stop := machine.hostAbiOperandsRun(state, hostabi.CommandTypeClockMonotonicNanosecondsWait, operands); stop != stopSlow {
		return stop
	}
	return machine.clockWaitStop(state)
}

// clockWaitStop returns StopTimeWait at the next instruction when the last
// command started a wait.
func (machine *Machine) clockWaitStop(state *hostabi.ProgramState) Stop {
	if state.ProgramStateWaitNanosecondsRead() == 0 {
		return stopSlow
	}
	machine.machineTimeWaiting = true
	return StopTimeWait
}

// clockWaitFinish waits for the rest of the wait after StopTimeWait. It
// returns false when the host stopped the run.
func (machine *Machine) clockWaitFinish() bool {
	machine.machineTimeWaiting = false
	machine.MachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeTimeWait)
	machine.MachineHostAbi.ProgramStateWaitRun()
	return !machine.MachineStopRequested.Load()
}

// MachineTimeWaitNanosecondsRead returns the rest of the wait after
// StopTimeWait, 0 when it is over.
func (machine *Machine) MachineTimeWaitNanosecondsRead() int64 {
	if !machine.machineTimeWaiting {
		return 0
	}
	return machine.MachineHostAbi.ProgramStateWaitNanosecondsRead()
}
