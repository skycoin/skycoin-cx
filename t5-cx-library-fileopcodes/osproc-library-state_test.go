//go:build unix && !nocxos

package fileopcodes

import (
	"os/exec"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t1-cx-library-osprocstate"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// osprocStateTestProcess starts a process that ends only when it is killed,
// as an object of the run of prgrm.
func osprocStateTestProcess(t *testing.T, prgrm *ast.CXProgram) (osprocstate.CommandRunGid, chan struct{}) {
	t.Helper()
	commandRuns := commandRunMngOf(prgrm)
	gid := commandRuns.CommandRunAlloc()
	cmd, done := exec.Command("sleep", "600"), make(chan struct{})
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	*commandRuns.CommandRunGet(gid) = osprocstate.CommandRun{CommandRunCommand: cmd, CommandRunDone: done, CommandRunWaitError: new(error)}
	go func() {
		cmd.Wait() //nolint:errcheck // it was killed
		close(done)
	}()
	return gid, done
}

// A run does not see the processes of another run, and the release of one run
// ends its own processes only.
func TestIntegrationOsprocProcessesPerRun(t *testing.T) {
	first, second := &ast.CXProgram{}, &ast.CXProgram{}
	gid, firstDone := osprocStateTestProcess(t, first)
	if commandRunMngOf(second).CommandRunGet(gid) != nil {
		t.Error("the second run finds the process of the first")
	}
	_, secondDone := osprocStateTestProcess(t, second)
	first.CxRunState.CxRunStateRelease()
	select {
	case <-firstDone:
	case <-time.After(20 * time.Second):
		t.Error("the process of the released run goes on")
	}
	select {
	case <-secondDone:
		t.Error("the process of the other run ended")
	default:
	}
	second.CxRunState.CxRunStateRelease()
	<-secondDone
}
