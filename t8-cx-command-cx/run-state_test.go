package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-cipherstate"
	networkbatch "github.com/skycoin/skycoin-cx/t1-cx-core-networkbatch"
	"github.com/skycoin/skycoin-cx/t6-cx-library-registry"
)

// The objects of one run are not in another run of the process: the first
// handle of each run is the same, and one run cannot use up the slots of
// another.
func TestFunctionalRunStateHashStatesPerRun(t *testing.T) {
	first, second := registry.ProgramMake(), registry.ProgramMake()
	for range cipherstate.HashStateMngCap {
		if _, free := first.CxRunState.HashStateMng.HashStateNew(); !free {
			t.Fatal("the first run has fewer hash states than HashStateMngCap")
		}
	}
	if _, free := first.CxRunState.HashStateMng.HashStateNew(); free {
		t.Error("the first run has more hash states than HashStateMngCap")
	}
	if handle, free := second.CxRunState.HashStateMng.HashStateNew(); !free || handle != 0 {
		t.Errorf("the second run got handle %d, %v, want 0", handle, free)
	}
	first.CxRunState.CxRunStateRelease()
	if first.CxRunState.HashStateMng.HashStateLen() != 0 || second.CxRunState.HashStateMng.HashStateLen() != 1 {
		t.Error("the release of the first run is not its own")
	}
}

// --net-record of one run is not the source of the run after it.
func TestFunctionalRunStateNetSourcePerRun(t *testing.T) {
	recording, problem := netSourceOf(cxCmdFlags{netRecord: t.TempDir() + "/record"})
	if problem != "" || recording.NetSourceMode != networkbatch.NetModeRecord {
		t.Fatalf("source %v, problem %q", recording, problem)
	}
	first, second := registry.ProgramMake(), registry.ProgramMake()
	first.CxRunState.CxRunStateNetSource = recording
	if second.CxRunState.CxRunStateNetSource.NetSourceMode != networkbatch.NetModeLive {
		t.Error("the second run records too")
	}
	if _, problem := netSourceOf(cxCmdFlags{netRecord: "a", netReplay: "b"}); problem == "" {
		t.Error("a record and a replay in one run give no problem")
	}
}
