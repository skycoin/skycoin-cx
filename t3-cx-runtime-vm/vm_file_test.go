//go:build !nocxos && (!cxcore || cxcorelibraryfile)

package vm

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-hostcommand"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// vmFileProviderLog is a provider that keeps the kinds it is given and
// answers every command with a fixed result, as a replay provider would.
type vmFileProviderLog struct {
	vmFileProviderLogKinds  []hostcommand.CommandKind
	vmFileProviderLogResult hostcommand.CommandResult
}

func (provider *vmFileProviderLog) ProviderName() string { return "log" }

func (provider *vmFileProviderLog) ProviderCommandClass(kind hostcommand.CommandKind) hostcommand.CommandClass {
	return hostcommand.CommandClassExternal
}

func (provider *vmFileProviderLog) ProviderCommandRun(command *hostcommand.Command, result *hostcommand.CommandResult) {
	provider.vmFileProviderLogKinds = append(provider.vmFileProviderLogKinds, command.CommandKind)
	*result = provider.vmFileProviderLogResult
}

// The file opcodes of the vm are commands on MachineHostProvider: the
// default provider fails a handle that is not open without allocating, and
// a provider the host sets answers in its place.
func TestMachineFileOpcodesRunCommands(t *testing.T) {
	machine := MachineNew(vmTestImage(ir.Func{}), 0)
	memory := make([]byte, 32)
	run := func() {
		valuetypes.I32Write(memory, 0, 1<<20)
		valuetypes.I64Write(memory, 4, 3)
		valuetypes.I32Write(memory, 12, 0)
		machine.fileOpcodeRun(ir.OpcodeFileSeek, memory, 0)
		machine.fileOpcodeRun(ir.OpcodeFileClose, memory, 0)
		machine.fileOpcodeRun(ir.OpcodeFileSync, memory, 0)
	}
	run()
	if valuetypes.BoolRead(memory, 4) || valuetypes.I64Read(memory, 16) != -1 {
		t.Errorf("a resource that is not open gives sync %v and seek %d", valuetypes.BoolRead(memory, 4), valuetypes.I64Read(memory, 16))
	}
	if allocations := testing.AllocsPerRun(100, run); allocations != 0 {
		t.Errorf("the file opcodes allocate %v times", allocations)
	}
	provider := &vmFileProviderLog{vmFileProviderLogResult: hostcommand.CommandResult{CommandResultIntegers: [hostcommand.CommandIntegerCount]int64{42}}}
	machine.MachineHostProvider = provider
	run()
	if valuetypes.I64Read(memory, 16) != 42 || len(provider.vmFileProviderLogKinds) != 3 || provider.vmFileProviderLogKinds[0] != hostcommand.CommandKindFileSeek {
		t.Errorf("the host provider saw %v and the seek gave %d", provider.vmFileProviderLogKinds, valuetypes.I64Read(memory, 16))
	}
}
