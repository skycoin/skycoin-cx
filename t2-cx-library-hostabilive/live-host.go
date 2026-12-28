// Package hostabilive answers the commands of the CX host ABI for a live run,
// docs/CxHostAbi.md. Each system has its own file.
package hostabilive

import (
	"time"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// LiveHost is the hostabi.CommandHost of a live run. It keeps the strings,
// buffers and open files of one program.
type LiveHost struct {
	liveHostStrings hostabi.StringTable
	liveHostBuffers hostabi.BufferTable
	liveHostFiles   hostabi.FileTable
	// liveHostFileProviderOf gives the provider of the program, nil for a
	// program without the library file.
	liveHostFileProviderOf func() hostcommand.Provider
	// liveHostRandomBitsNext draws from the seeded source of the program, nil
	// takes the source of the process.
	liveHostRandomBitsNext func() uint64
	liveHostClockStart     time.Time
	liveHostFileCommand    hostcommand.Command
	liveHostFileResult     hostcommand.CommandResult
}

// LiveHostMake returns an empty host whose monotonic clock starts now. Without
// fileProviderOf it has no files, without randomBitsNext its numbers are unseeded.
func LiveHostMake(fileProviderOf func() hostcommand.Provider, randomBitsNext func() uint64) *LiveHost {
	return &LiveHost{liveHostFileProviderOf: fileProviderOf, liveHostRandomBitsNext: randomBitsNext, liveHostClockStart: clockMonotonicStart()}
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
	case hostabi.CommandTypeFileOpenRead:
		host.fileOpen(command, hostcommand.CommandFileOpenModeRead, hostabi.FileAccessRead, false)
	case hostabi.CommandTypeFileOpenWrite:
		host.fileOpen(command, hostcommand.CommandFileOpenModeReadWrite, hostabi.FileAccessWrite, true)
	case hostabi.CommandTypeFileOpenAppend:
		host.fileOpen(command, hostcommand.CommandFileOpenModeReadWrite, hostabi.FileAccessAppend, true)
	case hostabi.CommandTypeFileCreate:
		host.fileOpen(command, hostcommand.CommandFileOpenModeCreate, hostabi.FileAccessWrite, false)
	case hostabi.CommandTypeFileClose:
		host.fileClose(command)
	case hostabi.CommandTypeFileBytesRead:
		host.fileBytesRead(command, bufferMemory)
	case hostabi.CommandTypeFileBytesWrite:
		host.fileBytesWrite(command, bufferMemory)
	case hostabi.CommandTypeFileSizeRead:
		host.fileSizeRead(command)
	case hostabi.CommandTypeFileRemove:
		host.fileRemove(command)
	case hostabi.CommandTypeClockMonotonicNanosecondsRead:
		host.clockMonotonicNanosecondsRead(command)
	case hostabi.CommandTypeRandomI64Generate:
		host.randomI64Generate(command)
	case hostabi.CommandTypeClockWallNanosecondsRead:
		clockWallNanosecondsRead(command)
	default:
		command.CommandErrorSet(hostabi.CommandErrorUnsupported)
	}
	return true
}
