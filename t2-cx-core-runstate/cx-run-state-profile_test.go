package runstate

import "testing"

// Each state gets the time from its entry to the next one, by the clock of the caller.
func TestFunctionalCxRunStateProfileTime(t *testing.T) {
	var state CxRunState
	now := int64(100)
	state.CxRunStateProfileStart(func() int64 { return now })
	for _, change := range []struct {
		nanoseconds int64
		code        CxRunStateCode
	}{{5, CxRunStateCodeInstructionsExecute}, {20, CxRunStateCodeHeapCollect}, {3, CxRunStateCodeInstructionsExecute}, {7, CxRunStateCodeHeapCollect}, {4, CxRunStateCodeEndedReturn}} {
		now += change.nanoseconds
		state.CxRunStateCodeSet(change.code)
	}
	for _, want := range []struct {
		code        CxRunStateCode
		entryCount  uint64
		nanoseconds int64
	}{{CxRunStateCodeNotStarted, 1, 5}, {CxRunStateCodeInstructionsExecute, 2, 27}, {CxRunStateCodeHeapCollect, 2, 7}, {CxRunStateCodeEndedReturn, 1, 0}, {CxRunStateCodeInputWait, 0, 0}} {
		if entryCount, nanoseconds := state.CxRunStateProfileOf().CxRunStateProfileRead(want.code); entryCount != want.entryCount || nanoseconds != want.nanoseconds {
			t.Errorf("%s: %d times, %d ns, want %d times, %d ns", CxRunStateCodeNameOf(want.code), entryCount, nanoseconds, want.entryCount, want.nanoseconds)
		}
	}
}
