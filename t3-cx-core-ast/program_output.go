package ast

import (
	"io"
	"os"
)

// OsprocCommandRunFunction runs one osproc.Run: command in directory, its
// output cut to maxSize bytes when maxSize is above 0, given up after
// timeoutMs milliseconds when timeoutMs is above 0.
type OsprocCommandRunFunction func(command []byte, maxSize int32, timeoutMs int32, directory []byte) (runError int32, exitCode int32, output []byte)

// ProgramStdoutWriterOf returns the writer the standard output of prgrm goes
// to: ProgramStdoutWriter when the host set one, otherwise os.Stdout.
func (prgrm *CXProgram) ProgramStdoutWriterOf() io.Writer {
	if prgrm.ProgramStdoutWriter != nil {
		return prgrm.ProgramStdoutWriter
	}
	return os.Stdout
}

// ProgramStderrWriterOf returns the writer the standard error of prgrm goes
// to: ProgramStderrWriter when the host set one, otherwise os.Stderr.
func (prgrm *CXProgram) ProgramStderrWriterOf() io.Writer {
	if prgrm.ProgramStderrWriter != nil {
		return prgrm.ProgramStderrWriter
	}
	return os.Stderr
}

// ProgramExitHalt ends the program with exitCode for os.Exit when the host
// keeps the process, and reports false when the process must exit instead.
func (prgrm *CXProgram) ProgramExitHalt(exitCode int32) bool {
	if !prgrm.ProgramExitHaltEnabled {
		return false
	}
	prgrm.ProgramExitCalled = true
	prgrm.ProgramExitCode = exitCode
	prgrm.ProgramHalted = true
	return true
}
