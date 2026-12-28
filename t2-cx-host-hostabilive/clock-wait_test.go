package hostabilive

import (
	"math"
	"testing"
	"time"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

func clockWaitTestRun(t *testing.T, state *hostabi.ProgramState, waitNanoseconds int64) hostabi.CommandError {
	t.Helper()
	command, taken := state.ProgramStateCommandTake(hostabi.CommandTypeClockMonotonicNanosecondsWait, 0)
	if !taken {
		t.Fatal("no struct")
	}
	command.CommandFieldSet(hostabi.ClockMonotonicNanosecondsWaitWaitNanosecondsOffset, waitNanoseconds)
	if !state.ProgramStateCommandRun(command, nil) {
		t.Fatal("the host ended the program")
	}
	return command.CommandErrorOf()
}

// The command returns at once and ProgramStateWaitRun returns when the time is over.
func TestFunctionalClockWaitTime(t *testing.T) {
	state := hostabi.ProgramStateMake(LiveHostMake(nil, nil), 0)
	start := time.Now()
	if commandError := clockWaitTestRun(t, state, int64(50*time.Millisecond)); commandError != hostabi.CommandErrorNone {
		t.Fatalf("error %d", commandError)
	}
	if rest := state.ProgramStateWaitNanosecondsRead(); rest > int64(50*time.Millisecond) {
		t.Errorf("%d ns are left of 50 ms", rest)
	}
	state.ProgramStateWaitRun()
	if passed := time.Since(start); passed < 50*time.Millisecond {
		t.Errorf("a wait of 50 ms ended after %s", passed)
	}
	if rest := state.ProgramStateWaitNanosecondsRead(); rest != 0 {
		t.Errorf("%d ns are left after the wait", rest)
	}
}

// 0 and a negative time do not wait, and the largest time does not overflow.
func TestFunctionalClockWaitLimits(t *testing.T) {
	state := hostabi.ProgramStateMake(LiveHostMake(nil, nil), 0)
	for _, limit := range []struct {
		waitNanoseconds int64
		commandError    hostabi.CommandError
		waits           bool
	}{{math.MaxInt64, hostabi.CommandErrorNone, true}, {0, hostabi.CommandErrorNone, false}, {-1, hostabi.CommandErrorRange, false}, {math.MinInt64, hostabi.CommandErrorRange, false}} {
		commandError := clockWaitTestRun(t, state, limit.waitNanoseconds)
		if waits := state.ProgramStateWaitNanosecondsRead() > 0; commandError != limit.commandError || waits != limit.waits {
			t.Errorf("%d: error %d, waits %t", limit.waitNanoseconds, commandError, waits)
		}
	}
}

// Another goroutine ends this wait and the later ones, and may do it twice.
func TestFunctionalClockWaitEnd(t *testing.T) {
	state := hostabi.ProgramStateMake(LiveHostMake(nil, nil), 0)
	clockWaitTestRun(t, state, int64(time.Hour))
	timer := time.AfterFunc(20*time.Millisecond, func() {
		state.ProgramStateWaitEnd()
		state.ProgramStateWaitEnd()
	})
	defer timer.Stop()
	state.ProgramStateWaitRun()
	clockWaitTestRun(t, state, int64(time.Hour))
	state.ProgramStateWaitRun()
}
