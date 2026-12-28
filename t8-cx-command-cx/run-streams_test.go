package cx

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// The Go stack of --debug-go-stack goes to the stderr of its run and not to
// that of the process.
func TestFunctionalDebugGoStackToRunStderr(t *testing.T) {
	dir := t.TempDir()
	program := programRunTestProgramWrite(t, dir, "divide.cx", "package main\n\nfunc main() {\n\tvar zero i32\n\ti32.print(1 / zero)\n}\n")
	for _, executor := range []string{"old", "vm"} {
		var stdout, stderr bytes.Buffer
		code := ProgramRun([]string{"--debug-go-stack", "--executor=" + executor, "--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &stdout, ProgramRunOptionsStderrWriter: &stderr})
		if code == valuetypes.CXSuccess || !strings.Contains(stderr.String(), "goroutine ") {
			t.Errorf("%s: exit %d, stderr %q", executor, code, stderr.String())
		}
	}
}

// The warning of a table that grew goes to the writer the caller gives.
func TestFunctionalObjectModelGrowWarningWriter(t *testing.T) {
	var state ast.CxIrState
	state.CxIrStateInit()
	state.CxIrStateMngGrowBoundary(io.Discard)
	lineMng := &state.CXLineMng
	for len(lineMng.CXLineMngOverflow) == 0 {
		lineMng.CXLineAlloc()
	}
	var stderr strings.Builder
	state.CxIrStateMngGrowBoundary(&stderr)
	if !strings.Contains(stderr.String(), "warning: object model CXLineMng grew from Cap ") {
		t.Errorf("the warning is %q", stderr.String())
	}
}
