package assert

import (
	"strings"
	"sync"
	"testing"
)

// runInvariantTestRun is one run whose check fails when broken is set.
func runInvariantTestRun(broken bool) (state RunInvariantState, failure *RunInvariantFailure, ended bool) {
	defer RunInvariantCatch(func(failed *RunInvariantFailure) { failure = failed })
	RunInvariantTrue(&state, !broken, "the count is wrong")
	return state, nil, true
}

func TestFunctionalRunInvariantEndsOneRun(t *testing.T) {
	var runs sync.WaitGroup
	for index := range 16 {
		runs.Go(func() {
			broken := index%4 == 0
			state, failure, ended := runInvariantTestRun(broken)
			if ended == broken || (failure != nil) != broken || state.RunInvariantStateFailure != failure {
				t.Errorf("run %d ended %v with %v, broken %v", index, ended, failure, broken)
			}
			if broken && (!strings.Contains(failure.Error(), "run-invariant_test.go:") || !strings.Contains(failure.Error(), "the count is wrong") || failure.RunInvariantFailureStack == "") {
				t.Errorf("the failure %q does not name the check", failure)
			}
		})
	}
	runs.Wait()
}

func TestFunctionalRunInvariantCatchLeavesOtherPanics(t *testing.T) {
	defer func() {
		if value := recover(); value != "other" {
			t.Errorf("the panic is %v, want other", value)
		}
	}()
	defer RunInvariantCatch(func(failure *RunInvariantFailure) { t.Error("caught another panic") })
	panic("other")
}
