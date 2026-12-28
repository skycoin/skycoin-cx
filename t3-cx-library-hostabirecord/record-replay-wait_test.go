package hostabirecord

import (
	"bytes"
	"testing"
	"time"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	hostabilive "github.com/skycoin/skycoin-cx/t2-cx-host-hostabilive"
)

func recordWaitTestRun(t *testing.T, host hostabi.CommandHost, waitNanoseconds int64) (state *hostabi.ProgramState, ran bool) {
	t.Helper()
	state = hostabi.ProgramStateMake(host, 0)
	command, _ := state.ProgramStateCommandTake(hostabi.CommandTypeClockMonotonicNanosecondsWait, 0)
	command.CommandFieldSet(hostabi.ClockMonotonicNanosecondsWaitWaitNanosecondsOffset, waitNanoseconds)
	return state, state.ProgramStateCommandRun(command, nil)
}

// A recorded run waits as its live host does. Its replay holds the command and
// does not wait, and a wait for another time differs from the record.
func TestFunctionalReplayWaitNone(t *testing.T) {
	var record bytes.Buffer
	recordHost := RecordHostMake(hostabilive.LiveHostMake(nil, nil), &record)
	state, ran := recordWaitTestRun(t, recordHost, int64(time.Hour))
	if !ran || state.ProgramStateWaitNanosecondsRead() == 0 {
		t.Fatal("the recorded run does not wait")
	}
	state.ProgramStateWaitEnd()
	state.ProgramStateWaitRun()
	if err := recordHost.RecordHostEnd(); err != nil {
		t.Fatal(err)
	}
	replayHost, err := ReplayHostMake(hostabilive.LiveHostMake(nil, nil), record.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if state, ran = recordWaitTestRun(t, replayHost, int64(time.Hour)); !ran || state.ProgramStateWaitNanosecondsRead() != 0 {
		t.Errorf("the replay ran %t and has a wait of %d ns", ran, state.ProgramStateWaitNanosecondsRead())
	}
	if err := replayHost.ReplayHostEnd(); err != nil {
		t.Error(err)
	}
	if replayHost, err = ReplayHostMake(hostabilive.LiveHostMake(nil, nil), record.Bytes()); err != nil {
		t.Fatal(err)
	}
	if _, ran = recordWaitTestRun(t, replayHost, 1); ran {
		t.Error("the replay accepts a wait for another time")
	}
}
