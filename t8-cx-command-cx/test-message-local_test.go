package cx

import (
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

const testMessageLocalSource = `package main

func check(a i32, b i32) {
	var pad i32 = a + b
	var message str = "local message"
	test(a, b, message)
	i32.print(pad)
}

func main() {
	var x i32 = 5
	check(x, 6)
	check(x, x)
}
`

// A failed test whose message is a local str of a called function prints
// that message, and the run goes on to the end, on both loops.
func TestFunctionalTestMessageLocal(t *testing.T) {
	want := "tl.cx: 6: result was not equal to the expected value; local message\n11\n10\n"
	for _, executor := range []string{"vm", "old"} {
		code, output := astSourceProgramRunOutputText(t, "tl.cx", testMessageLocalSource, "--executor="+executor)
		if code != int(valuetypes.CXAssert) || output != want {
			t.Errorf("%s: exit %d, output %q, want %d and %q", executor, code, output, valuetypes.CXAssert, want)
		}
	}
}
