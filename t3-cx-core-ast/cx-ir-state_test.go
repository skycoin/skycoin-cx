package ast

import (
	"strings"
	"testing"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

// objmodelTestRunInvariant runs managerCall, which must end run with a failed
// check whose text has want.
func objmodelTestRunInvariant(t *testing.T, run *assert.RunInvariantState, want string, managerCall func()) {
	t.Helper()
	func() {
		defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {})
		managerCall()
	}()
	if run.RunInvariantStateFailure == nil || !strings.Contains(run.RunInvariantStateFailure.Error(), want) {
		t.Errorf("the failure is %v, want %q", run.RunInvariantStateFailure, want)
	}
}

func TestCxIrState(t *testing.T) {
	var state CxIrState
	state.CxIrStateInit()
	if state.CXProgramMng.CXProgramCap() != 1 || state.CXProgramMng.CXProgramMngGrowable {
		t.Fatal("the program manager must have a fixed Cap of 1")
	}
	if state.CXCallMng.CXCallCap() == 0 || state.CXCallMng.CXCallMngGrowable {
		t.Fatal("the call manager must have a fixed Cap")
	}
	lens := state.CxIrStateMngLens()
	if len(lens) != 14 {
		t.Fatalf("%d managers, want 14", len(lens))
	}
	seen := map[objmodel.TypeTag]bool{}
	for _, managerLen := range lens {
		if seen[managerLen.TypeTag] || managerLen.LiveCount != 0 || objmodel.GidTypeTagNameTable[managerLen.TypeTag] == "" {
			t.Fatalf("manager of tag %#x repeated, not empty or unnamed", managerLen.TypeTag)
		}
		seen[managerLen.TypeTag] = true
	}

	program := state.CXProgramMng.CXProgramAlloc()
	state.CXProgramMng.CXProgramGet(program).Version = 1
	argument := state.CXArgumentMng.CXArgumentAlloc()
	state.CxIrStateTeardown1()
	if state.CXProgramMng.CXProgramLen() != 0 {
		t.Fatal("Teardown1 left the program live")
	}
	// Teardown1 does not walk the owners yet (#300), so release by hand.
	state.CXArgumentMng.CXArgumentRelease(argument)
	state.CxIrStateTeardown2()
	for _, managerLen := range state.CxIrStateMngLens() {
		if managerLen.LiveCount != 0 {
			t.Fatalf("manager %s has Len %d after teardown", objmodel.GidTypeTagNameTable[managerLen.TypeTag], managerLen.LiveCount)
		}
	}
	if state.CXProgramMng.CXProgramCap() != 0 || state.CXCallMng.CXCallCap() != 0 {
		t.Fatal("Teardown2 left a manager array")
	}
}

func TestUnreachableAssertCxIrStateTeardown(t *testing.T) {
	var state CxIrState
	state.CxIrStateInit()
	state.CXLineMng.CXLineAlloc()
	state.CxIrStateTeardown1()
	objmodelTestRunInvariant(t, &state.CxIrStateRunInvariant, "CXLineMngTeardown with 1 live objects", state.CxIrStateTeardown2)
}
