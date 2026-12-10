package cx

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// Two struct types with a method of the same name each call their own, and
// the call stack names a method by its receiver and its name.
func TestFunctionalMethodSameNameTwoReceivers(t *testing.T) {
	const source = `package main

type Point struct {
	x i32
}

type Line struct {
	x i32
}

func (p Point) dist() (d i32) {
	d = p.x + 1
}

func (l Line) dist() (d i32) {
	d = 30 / l.x
}

func main() {
	var p Point
	p.x = 2
	var l Line
	l.x = 3
	printf("%d %d\n", p.dist(), l.dist())
	l.x = 0
	printf("%d\n", l.dist())
}
`
	code, output := astSourceProgramRunOutputText(t, "methods.cx", source)
	if code != valuetypes.CXRuntimeError || !strings.HasPrefix(output, "3 10\n") || !strings.Contains(output, "===Callstack===\n>>> Line.dist()\n") {
		t.Errorf("exit %d, output %q", code, output)
	}
}
