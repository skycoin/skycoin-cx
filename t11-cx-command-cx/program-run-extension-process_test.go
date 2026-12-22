package cx

import (
	"bytes"
	"context"
	"testing"
	"time"
)

// programRunExtensionProcess is a program a test runs through ProgramRun. The
// output and the code are read after programRunExtensionProcessEnd closes.
type programRunExtensionProcess struct {
	programRunExtensionProcessOutput bytes.Buffer
	programRunExtensionProcessCode   int
	programRunExtensionProcessStop   context.CancelFunc
	programRunExtensionProcessEnd    chan struct{}
}

// programRunExtensionProcessEndWait fails unless the program ends with code
// and output.
func (process *programRunExtensionProcess) programRunExtensionProcessEndWait(t *testing.T, code int, output string) {
	t.Helper()
	select {
	case <-process.programRunExtensionProcessEnd:
	case <-time.After(programRunNetDeadline):
		t.Fatal("the program did not end")
	}
	if printed := process.programRunExtensionProcessOutput.String(); process.programRunExtensionProcessCode != code || printed != output {
		t.Errorf("the program returned %d and printed %q, want %d and %q", process.programRunExtensionProcessCode, printed, code, output)
	}
}
