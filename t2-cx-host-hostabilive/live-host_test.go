package hostabilive

import (
	"math/rand/v2"
	"testing"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// liveHostTestRun runs a command without inputs and returns its output.
func liveHostTestRun(t *testing.T, host *LiveHost, commandType hostabi.CommandType) int64 {
	t.Helper()
	state := hostabi.ProgramStateMake(host, 0)
	command, taken := state.ProgramStateCommandTake(commandType, 0)
	if !taken || !state.ProgramStateCommandRun(command, make([]byte, hostabi.BufferMemorySizeBytes)) || command.CommandErrorOf() != hostabi.CommandErrorNone {
		t.Fatalf("command %#x did not run", uint16(commandType))
	}
	return command.CommandField(hostabi.CommandHeaderSizeBytes)
}

func TestFunctionalRandomSeededEqual(t *testing.T) {
	const seed = "0123456789abcdef0123456789abcdef"
	want := rand.NewChaCha8([32]byte([]byte(seed)))
	host := LiveHostMake(nil, rand.NewChaCha8([32]byte([]byte(seed))).Uint64)
	for range 3 {
		if got, number := liveHostTestRun(t, host, hostabi.CommandTypeRandomI64Generate), int64(want.Uint64()); got != number {
			t.Errorf("a seeded host gives %d, the source %d", got, number)
		}
	}
	unseeded := LiveHostMake(nil, nil)
	first := liveHostTestRun(t, unseeded, hostabi.CommandTypeRandomI64Generate)
	if liveHostTestRun(t, unseeded, hostabi.CommandTypeRandomI64Generate) == first {
		t.Error("two random numbers are equal")
	}
}

func TestFunctionalClockMonotonicOrder(t *testing.T) {
	host := LiveHostMake(nil, nil)
	previous := int64(0)
	for range 1000 {
		now := liveHostTestRun(t, host, hostabi.CommandTypeClockMonotonicNanosecondsRead)
		if now < previous {
			t.Fatalf("the monotonic clock went from %d to %d", previous, now)
		}
		previous = now
	}
}
