package hostabi

import (
	"reflect"
	"testing"
)

type programStateTestHost struct{ commands []CommandType }

func (host *programStateTestHost) CommandHostRun(command Command, _ []byte) bool {
	host.commands = append(host.commands, command.CommandTypeOf())
	for offset := CommandErrorOffset; offset < len(command); offset += CommandFieldSizeBytes {
		command.CommandFieldSet(offset, -1)
	}
	return true
}

// A struct of each fixed command starts at a multiple of 8, has its header, and
// shows no output or error of the command before it, which filled every field.
func TestFunctionalProgramStateFixedCommand(t *testing.T) {
	host := &programStateTestHost{}
	state := ProgramStateMake(host, 0)
	count := 0
	for _, definition := range CommandDefinitionTable {
		commandType := definition.CommandDefinitionType
		if commandType.CommandTypeVariable() {
			continue
		}
		count++
		command, taken := state.ProgramStateCommandTake(commandType, 0)
		index := commandType.CommandTypeIndex()
		if !taken || len(command) != CommandSizeTable[index] || command.CommandTypeOf() != commandType || reflect.ValueOf(&command[0]).Pointer()%8 != 0 {
			t.Fatalf("command %#x: %v, taken %v", uint16(commandType), command, taken)
		}
		if command.CommandErrorOf() != CommandErrorNone {
			t.Errorf("command %#x holds an older error", uint16(commandType))
		}
		for offset := CommandHeaderSizeBytes + CommandFieldSizeBytes*CommandInputCountTable[index]; offset < len(command); offset += CommandFieldSizeBytes {
			if command.CommandField(offset) != 0 {
				t.Errorf("command %#x holds an older output at %d", uint16(commandType), offset)
			}
		}
		if !state.ProgramStateCommandRun(command, nil) || len(host.commands) != count || host.commands[count-1] != commandType {
			t.Fatalf("command %#x ran as %v", uint16(commandType), host.commands)
		}
		state.ProgramStateCommandsReclaim()
	}
}

// A command with bytes runs from the ring, and one larger than the ring is not taken.
func TestFunctionalProgramStateVariableCommand(t *testing.T) {
	host := &programStateTestHost{}
	state := ProgramStateMake(host, 0)
	for range 3 {
		command, taken := state.ProgramStateCommandTake(CommandTypeStringCreate, RingSizeBytes-CommandSizeTable[CommandTypeStringCreate.CommandTypeIndex()])
		if !taken || len(command) != RingSizeBytes || !state.ProgramStateCommandRun(command, nil) {
			t.Fatal("a command as large as the ring does not run")
		}
		state.ProgramStateCommandsReclaim()
	}
	if len(host.commands) != 3 {
		t.Errorf("%d commands ran, want 3", len(host.commands))
	}
	if _, taken := state.ProgramStateCommandTake(CommandTypeStringCreate, RingSizeBytes); taken {
		t.Error("a command larger than the ring fits")
	}
}
