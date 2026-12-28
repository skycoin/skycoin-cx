// Package hostabilive answers the commands of the CX host ABI for a live run,
// docs/CxHostAbi.md. Each system has its own file.
package hostabilive

import (
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// LiveHost is the hostabi.CommandHost of a live run. It keeps the strings and
// buffers of one program.
type LiveHost struct {
	liveHostStrings hostabi.StringTable
	liveHostBuffers hostabi.BufferTable
}

// LiveHostMake returns a host without strings and buffers.
func LiveHostMake() *LiveHost {
	return &LiveHost{}
}

// CommandHostRun answers command in place. A live host never ends the program.
func (host *LiveHost) CommandHostRun(command hostabi.Command, bufferMemory []byte) bool {
	switch command.CommandTypeOf() {
	case hostabi.CommandTypeTestSumProduct:
		testSumProduct(command)
	case hostabi.CommandTypeStringCreate:
		host.stringCreate(command)
	case hostabi.CommandTypeStringReferenceRemove:
		host.stringReferenceRemove(command)
	case hostabi.CommandTypeBufferCreate:
		host.bufferCreate(command, bufferMemory)
	case hostabi.CommandTypeBufferReferenceAdd:
		host.bufferReferenceAdd(command)
	case hostabi.CommandTypeBufferReferenceRemove:
		host.bufferReferenceRemove(command)
	case hostabi.CommandTypeBufferBytesWrite:
		host.bufferBytesWrite(command, bufferMemory)
	case hostabi.CommandTypeBufferBytesRead:
		host.bufferBytesRead(command, bufferMemory)
	default:
		command.CommandErrorSet(hostabi.CommandErrorUnsupported)
	}
	return true
}
