package hostabi

import "testing"

// Of all bits, the ones a limit does not divide evenly are refused, and the
// others give a number below the limit.
func TestFunctionalRandomNumberReduce(t *testing.T) {
	const largest = 1<<64 - 1
	for _, c := range []struct {
		randomBits, limit, number uint64
		accepted                  bool
	}{
		{0, 3, 0, false},
		{1, 3, 0, true},
		{largest, 3, 2, true},
		{0, 4, 0, true},
		{largest, 4, 3, true},
		{0, 1, 0, true},
		{largest, 1, 0, true},
		{1 << 63, 100, 50, false},
		{1<<63 + 1, 100, 50, true},
		{0, largest, 0, false},
		{1, largest, 0, true},
		{largest, largest, largest - 1, true},
	} {
		if number, accepted := RandomNumberReduce(c.randomBits, c.limit); accepted != c.accepted || accepted && number != c.number {
			t.Errorf("bits %d below %d: %d, %v, want %d, %v", c.randomBits, c.limit, number, accepted, c.number, c.accepted)
		}
	}
}
