package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// TestFunctionalParseMemoryString checks the sizes of --heap-initial,
// --heap-max and --stack-size: a number of bytes, or a number with the
// suffix G, M or K in either case, and a malformed size as InvalidPointer.
func TestFunctionalParseMemoryString(t *testing.T) {
	for memorySizeText, want := range map[string]valuetypes.Pointer{
		"4096": 4096,
		"2K":   2048,
		"2k":   2048,
		"3M":   3 << 20,
		"1.5m": 3 << 19,
		"1G":   1 << 30,
		"1g":   1 << 30,
		"-1":   valuetypes.InvalidPointer,
		"1X":   valuetypes.InvalidPointer,
		"M":    valuetypes.InvalidPointer,
		"x1":   valuetypes.InvalidPointer,
	} {
		if got := parseMemoryString(memorySizeText); got != want {
			t.Errorf("parseMemoryString(%q) = %d, want %d", memorySizeText, got, want)
		}
	}
}
