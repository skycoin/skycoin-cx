package hostabi

// BufferMemorySizeBytes is the size of cx_host_abi.buffer_memory, the global
// that holds the bytes of every buffer of a program.
const BufferMemorySizeBytes = 1 << 20

// ProgramState is the host ABI of one program run: its ring and its host. Both
// loops run commands through it.
type ProgramState struct {
	programStateRing Ring
	programStateHost CommandHost
	// ProgramStateBufferMemoryStart is the address of buffer_memory in the
	// memory of the program.
	ProgramStateBufferMemoryStart uint32
}

// ProgramStateMake returns the state of a run that host answers.
func ProgramStateMake(host CommandHost, bufferMemoryStart uint32) *ProgramState {
	return &ProgramState{programStateRing: RingMake(RingSizeBytes), programStateHost: host, ProgramStateBufferMemoryStart: bufferMemoryStart}
}

// ProgramStateCommandTake clears room for a command with bytesCount bytes
// after its fields, false when the ring has none.
func (state *ProgramState) ProgramStateCommandTake(commandType CommandType, bytesCount int) (Command, bool) {
	if bytesCount < 0 || bytesCount > RingSizeBytes {
		return nil, false
	}
	return state.programStateRing.RingTake(commandType, CommandSizeTable[commandType.CommandTypeIndex()]+bytesCount)
}

// ProgramStateCommandsRun runs the commands taken since the last call, in
// order. memory is the memory of the program. False ends the program.
func (state *ProgramState) ProgramStateCommandsRun(memory []byte) bool {
	var bufferMemory []byte
	if start := uint64(state.ProgramStateBufferMemoryStart); start != 0 && start+BufferMemorySizeBytes <= uint64(len(memory)) {
		bufferMemory = memory[start : start+BufferMemorySizeBytes : start+BufferMemorySizeBytes]
	}
	for {
		command, found := state.programStateRing.RingNext()
		if !found {
			return true
		}
		if !state.programStateHost.CommandHostRun(command, bufferMemory) {
			return false
		}
	}
}

// ProgramStateCommandsReclaim frees the commands that ran, after the program
// read their outputs.
func (state *ProgramState) ProgramStateCommandsReclaim() {
	state.programStateRing.RingReclaim()
}
