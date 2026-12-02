//go:build !nocxos && (!cxcore || cxcorelibraryfile)

package vm

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-hostcommand"
	fileprovider "github.com/skycoin/skycoin-cx/t2-cx-runtime-fileprovider"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// machineHostProviderDefault is the provider MachineNew gives: the file
// system provider without a backing, which reaches the open handles.
func machineHostProviderDefault() hostcommand.Provider {
	return &fileprovider.FileSystemProvider{}
}

// fileOpcodeRun runs the file opcode op on the block at offset as a host
// command on MachineHostProvider, decisions D119 and D201. A build with
// nocxos or a core without cxcorelibraryfile leaves this file out, see
// vm_file_off.go.
func (machine *Machine) fileOpcodeRun(op ir.Opcode, memory []byte, offset uint32) {
	command := &machine.machineCommand
	result := &machine.machineCommandResult
	resource := int64(valuetypes.I32Read(memory, valuetypes.Pointer(offset)))
	switch op {
	case ir.OpcodeFileClose:
		*command = hostcommand.CommandFileCloseMake(resource)
		machine.MachineHostProvider.ProviderCommandRun(command, result)
		valuetypes.BoolWrite(memory, valuetypes.Pointer(offset+4), result.CommandResultCode == 0)
	case ir.OpcodeFileSeek:
		*command = hostcommand.CommandFileSeekMake(resource, valuetypes.I64Read(memory, valuetypes.Pointer(offset+4)), int64(valuetypes.I32Read(memory, valuetypes.Pointer(offset+12))))
		machine.MachineHostProvider.ProviderCommandRun(command, result)
		position := int64(-1)
		if result.CommandResultCode == 0 {
			position = result.CommandResultIntegers[0]
		}
		valuetypes.I64Write(memory, valuetypes.Pointer(offset+16), position)
	case ir.OpcodeFileSync:
		*command = hostcommand.CommandFileSyncMake(resource)
		machine.MachineHostProvider.ProviderCommandRun(command, result)
		valuetypes.BoolWrite(memory, valuetypes.Pointer(offset+4), result.CommandResultCode == 0)
	}
}
