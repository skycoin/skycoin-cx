package vm

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// hostAbiBlockFieldSizeBytes is the size of an i64 of the block at sp.
const hostAbiBlockFieldSizeBytes = uint32(hostabi.CommandFieldSizeBytes)

// hostAbiCommandTypes is the command of each host ABI opcode. Read only.
var hostAbiCommandTypes = [...]hostabi.CommandType{
	ir.OpcodeHostAbiTestSumProduct - ir.OpcodeHostAbiFirst:                hostabi.CommandTypeTestSumProduct,
	ir.OpcodeHostAbiStringCreate - ir.OpcodeHostAbiFirst:                  hostabi.CommandTypeStringCreate,
	ir.OpcodeHostAbiStringReferenceRemove - ir.OpcodeHostAbiFirst:         hostabi.CommandTypeStringReferenceRemove,
	ir.OpcodeHostAbiBufferCreate - ir.OpcodeHostAbiFirst:                  hostabi.CommandTypeBufferCreate,
	ir.OpcodeHostAbiBufferReferenceAdd - ir.OpcodeHostAbiFirst:            hostabi.CommandTypeBufferReferenceAdd,
	ir.OpcodeHostAbiBufferReferenceRemove - ir.OpcodeHostAbiFirst:         hostabi.CommandTypeBufferReferenceRemove,
	ir.OpcodeHostAbiBufferBytesWrite - ir.OpcodeHostAbiFirst:              hostabi.CommandTypeBufferBytesWrite,
	ir.OpcodeHostAbiBufferBytesRead - ir.OpcodeHostAbiFirst:               hostabi.CommandTypeBufferBytesRead,
	ir.OpcodeHostAbiFileOpenRead - ir.OpcodeHostAbiFirst:                  hostabi.CommandTypeFileOpenRead,
	ir.OpcodeHostAbiFileOpenWrite - ir.OpcodeHostAbiFirst:                 hostabi.CommandTypeFileOpenWrite,
	ir.OpcodeHostAbiFileOpenAppend - ir.OpcodeHostAbiFirst:                hostabi.CommandTypeFileOpenAppend,
	ir.OpcodeHostAbiFileCreate - ir.OpcodeHostAbiFirst:                    hostabi.CommandTypeFileCreate,
	ir.OpcodeHostAbiFileClose - ir.OpcodeHostAbiFirst:                     hostabi.CommandTypeFileClose,
	ir.OpcodeHostAbiFileBytesRead - ir.OpcodeHostAbiFirst:                 hostabi.CommandTypeFileBytesRead,
	ir.OpcodeHostAbiFileBytesWrite - ir.OpcodeHostAbiFirst:                hostabi.CommandTypeFileBytesWrite,
	ir.OpcodeHostAbiFileSizeRead - ir.OpcodeHostAbiFirst:                  hostabi.CommandTypeFileSizeRead,
	ir.OpcodeHostAbiFileRemove - ir.OpcodeHostAbiFirst:                    hostabi.CommandTypeFileRemove,
	ir.OpcodeHostAbiClockMonotonicNanosecondsRead - ir.OpcodeHostAbiFirst: hostabi.CommandTypeClockMonotonicNanosecondsRead,
	ir.OpcodeHostAbiRandomI64Generate - ir.OpcodeHostAbiFirst:             hostabi.CommandTypeRandomI64Generate,
	ir.OpcodeHostAbiClockWallNanosecondsRead - ir.OpcodeHostAbiFirst:      hostabi.CommandTypeClockWallNanosecondsRead,
}

// hostAbiOpcodeRun runs the command op on the block at offset. A machine
// without a host, as the one of sys/cxir, does not run it.
func (machine *Machine) hostAbiOpcodeRun(op ir.Opcode, offset uint32) Stop {
	state := machine.MachineHostAbi
	if state == nil {
		return machine.slowStop(StopOpcodeInvalid)
	}
	if op >= ir.OpcodeHostAbiFileOpenRead && op <= ir.OpcodeHostAbiFileRemove && machine.fileLogOutputFlushNeeded() {
		machine.machineResumePc = machine.MachinePc
		return StopOutputFlush
	}
	commandType := hostAbiCommandTypes[op-ir.OpcodeHostAbiFirst]
	switch op {
	case ir.OpcodeHostAbiStringCreate:
		return machine.hostAbiStringCreate(state, offset)
	case ir.OpcodeHostAbiBufferBytesWrite, ir.OpcodeHostAbiBufferBytesRead:
		return machine.hostAbiBufferBytes(state, commandType, offset)
	}
	inputBytes := uint32(hostabi.CommandInputCountTable[commandType.CommandTypeIndex()]) * hostAbiBlockFieldSizeBytes
	command, taken := state.ProgramStateCommandTake(commandType, 0)
	if !taken {
		return machine.hostAbiRefuse(commandType, offset+inputBytes, hostabi.CommandErrorRingFull)
	}
	copy(command[hostabi.CommandHeaderSizeBytes:], machine.MachineMemory[offset:offset+inputBytes])
	return machine.hostAbiFinish(state, command, inputBytes, offset+inputBytes)
}

// hostAbiStringCreate runs string_create on the block str, string, error.
func (machine *Machine) hostAbiStringCreate(state *hostabi.ProgramState, offset uint32) Stop {
	text, valid := memoryStrRead(machine.MachineMemory, offset, machine.machineHeapEnd)
	if !valid {
		return machine.slowStop(StopAddressInvalid)
	}
	outputs := offset + machinePointerSizeBytes
	command, taken := state.ProgramStateCommandTake(hostabi.CommandTypeStringCreate, len(text))
	if !taken {
		return machine.hostAbiRefuse(hostabi.CommandTypeStringCreate, outputs, hostabi.CommandErrorRingFull)
	}
	command.CommandFieldSet(hostabi.StringCreateByteCountOffset, int64(len(text)))
	copy(command[hostabi.StringCreateBytesOffset:], text)
	return machine.hostAbiFinish(state, command, hostAbiBlockFieldSizeBytes, outputs)
}

// hostAbiBufferBytes runs buffer_bytes_write or buffer_bytes_read on the block
// buffer, start, count, the address and size of a ui8 array, error.
func (machine *Machine) hostAbiBufferBytes(state *hostabi.ProgramState, commandType hostabi.CommandType, offset uint32) Stop {
	memory := machine.MachineMemory
	bytesOperand := offset + 3*hostAbiBlockFieldSizeBytes
	address := rPointer(memory, bytesOperand)
	sizeBytes := rPointer(memory, bytesOperand+machinePointerSizeBytes)
	outputs := bytesOperand + 2*machinePointerSizeBytes
	if address > uint64(len(memory)) || sizeBytes > uint64(len(memory))-address {
		return machine.slowStop(StopAddressInvalid)
	}
	count := valuetypes.I64Read(memory, valuetypes.Pointer(offset+2*hostAbiBlockFieldSizeBytes))
	if count < 0 || uint64(count) > sizeBytes {
		return machine.hostAbiRefuse(commandType, outputs, hostabi.CommandErrorRange)
	}
	content := memory[address : address+uint64(count)]
	command, taken := state.ProgramStateCommandTake(commandType, len(content))
	if !taken {
		return machine.hostAbiRefuse(commandType, outputs, hostabi.CommandErrorRingFull)
	}
	copy(command[hostabi.CommandHeaderSizeBytes:], memory[offset:bytesOperand])
	if commandType == hostabi.CommandTypeBufferBytesWrite {
		copy(command[hostabi.BufferBytesWriteBytesOffset:], content)
	}
	stop := machine.hostAbiFinish(state, command, bytesOperand-offset, outputs)
	if stop == stopSlow && commandType == hostabi.CommandTypeBufferBytesRead && command.CommandErrorOf() == hostabi.CommandErrorNone {
		copy(content, command[hostabi.BufferBytesReadBytesOffset:])
	}
	return stop
}

// hostAbiFinish runs command and copies its outputs, the fields after
// inputBytes, and its error to the block at outputs.
func (machine *Machine) hostAbiFinish(state *hostabi.ProgramState, command hostabi.Command, inputBytes uint32, outputs uint32) Stop {
	if !state.ProgramStateCommandRun(command, machine.MachineMemory) {
		return machine.slowStop(StopHostAbiEnded)
	}
	fieldsEnd := uint32(hostabi.CommandSizeTable[command.CommandTypeOf().CommandTypeIndex()])
	copied := copy(machine.MachineMemory[outputs:], command[hostabi.CommandHeaderSizeBytes+inputBytes:fieldsEnd])
	valuetypes.I64Write(machine.MachineMemory, valuetypes.Pointer(outputs+uint32(copied)), int64(command.CommandErrorOf()))
	state.ProgramStateCommandsReclaim()
	return stopSlow
}

// hostAbiRefuse writes 0 to the outputs of a command that did not run and
// commandError after them.
func (machine *Machine) hostAbiRefuse(commandType hostabi.CommandType, outputs uint32, commandError hostabi.CommandError) Stop {
	index := commandType.CommandTypeIndex()
	outputBytes := uint32(hostabi.CommandSizeTable[index]-hostabi.CommandHeaderSizeBytes) - uint32(hostabi.CommandInputCountTable[index])*hostAbiBlockFieldSizeBytes
	clear(machine.MachineMemory[outputs : outputs+outputBytes])
	valuetypes.I64Write(machine.MachineMemory, valuetypes.Pointer(outputs+outputBytes), int64(commandError))
	return stopSlow
}
