package hostabi

import "testing"

// Commands lie at multiples of 8 in the order they were taken, a filler covers
// the end, and a cleared struct never shows the bytes of an older one.
func TestFunctionalRingOrderAndEnd(t *testing.T) {
	ring := RingMake(128)
	first, taken := ring.RingTake(CommandTypeTestSumProduct, 48)
	if !taken || len(first) != 48 || first.CommandTypeOf() != CommandTypeTestSumProduct {
		t.Fatalf("first command %v, taken %v", first, taken)
	}
	first.CommandFieldSet(TestSumProductFirstNumberOffset, -1)
	if _, taken = ring.RingTake(CommandTypeStringCreate, 33); !taken {
		t.Fatal("no room for 33 bytes after 48 of 128")
	}
	if _, taken = ring.RingTake(CommandTypeTestSumProduct, 48); taken {
		t.Fatal("a command fits in a full ring")
	}
	for _, want := range []CommandType{CommandTypeTestSumProduct, CommandTypeStringCreate} {
		if command, found := ring.RingNext(); !found || command.CommandTypeOf() != want {
			t.Fatalf("next command %v, want type %d", command, want)
		}
	}
	if _, found := ring.RingNext(); found {
		t.Fatal("a command runs twice")
	}
	if _, taken = ring.RingTake(CommandTypeTestSumProduct, 48); taken {
		t.Fatal("a command overwrites outputs the program has not read")
	}
	ring.RingReclaim()
	small, _ := ring.RingTake(CommandTypeStringReferenceRemove, 24)
	wrapped, taken := ring.RingTake(CommandTypeTestSumProduct, 48)
	if !taken || small == nil {
		t.Fatal("no room after the reclaim")
	}
	if wrapped.CommandField(TestSumProductFirstNumberOffset) != 0 {
		t.Error("the struct holds bytes of an older command")
	}
	ring.RingNext()
	if command, found := ring.RingNext(); !found || &command[0] != &wrapped[0] {
		t.Error("the filler hides the command after it")
	}
}

// An empty ring takes a command of its full size wherever it stands, and never
// a larger one.
func TestFunctionalRingFullSize(t *testing.T) {
	ring := RingMake(128)
	for _, sizeBytes := range []int{24, 128, 40, 128} {
		if _, taken := ring.RingTake(CommandTypeStringCreate, sizeBytes); !taken {
			t.Fatalf("no room for %d bytes in an empty ring", sizeBytes)
		}
		ring.RingNext()
		ring.RingReclaim()
	}
	if _, taken := ring.RingTake(CommandTypeStringCreate, 129); taken {
		t.Error("a command larger than the ring fits")
	}
}
