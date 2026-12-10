package cx

import (
	"context"
	"io"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// ProgramRunOptions are what the host gives a run of ProgramRun. A nil field
// takes what the cx command takes.
type ProgramRunOptions struct {
	// ProgramRunOptionsStdoutWriter and ProgramRunOptionsStderrWriter take
	// the output of the run, os.Stdout and os.Stderr when nil.
	ProgramRunOptionsStdoutWriter io.Writer
	ProgramRunOptionsStderrWriter io.Writer
	// ProgramRunOptionsStdinReader is the input of read() and of the terminal
	// library. Nil reads as the end of input.
	ProgramRunOptionsStdinReader io.Reader
	// ProgramRunOptionsOsprocCommandRun answers osproc.Run in place of a
	// started process. Nil starts a process, as cx does.
	ProgramRunOptionsOsprocCommandRun ast.OsprocCommandRunFunction
	// ProgramRunOptionsStopContext stops the run when it is done, even a run
	// that makes no host calls. The old loop stops before its next step and
	// vm at its next backward jump. The run prints no error and ProgramRun
	// returns valuetypes.CXRuntimeStopped. Nil never stops the run.
	ProgramRunOptionsStopContext context.Context

	// programRunStateRelease ends the part of the run that holds
	// programRunStateLock. ProgramRun sets it.
	programRunStateRelease func()
}
