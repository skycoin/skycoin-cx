package cx

import (
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

const printLongStrSource = `package main

import "sys/string"

func main() {
	var text str = "ab\\%cd"
	for i := 0; i < 15; i++ {
		text = string.Concatenation(text, text)
	}
	string.PrintLine(text)
	printf("%s|\n", text)
	printf("%d\n", len(text))
}
`

// A str three times longer than the 64 KiB output buffer of the executor
// prints whole, each part once, as a line and through printf, on both loops.
func TestFunctionalPrintLongStr(t *testing.T) {
	text := strings.Repeat(`ab\%cd`, 32768)
	want := text + "\n" + text + "|\n196608\n"
	for _, executor := range []string{"vm", "old"} {
		code, output := astSourceProgramRunOutputText(t, "long.cx", printLongStrSource, "--executor="+executor)
		if code != int(valuetypes.CXSuccess) || output != want {
			t.Errorf("%s: exit %d, %d bytes, want 0 and %d bytes", executor, code, len(output), len(want))
		}
	}
}
