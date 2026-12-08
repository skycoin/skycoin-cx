package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-library-terminal"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t1-cx-library-terminalos"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	core "github.com/skycoin/skycoin-cx/t5-cx-runtime-core"
)

// terminalScreenTest is a terminal of 100 by 30 whose input is the keys of
// a text interface, which writes its control sequences to the prints.
type terminalScreenTest struct {
	terminalScreenTestInput []byte
	terminalScreenTestRaw   bool
}

func (screen *terminalScreenTest) ScreenSizeGet() (int32, int32) { return 100, 30 }
func (screen *terminalScreenTest) ScreenWrite(sequence []byte)   {}
func (screen *terminalScreenTest) ScreenRawSet(raw bool) bool {
	screen.terminalScreenTestRaw = raw
	return true
}
func (screen *terminalScreenTest) ScreenInputRead(buffer []byte) int {
	count := copy(buffer, screen.terminalScreenTestInput)
	screen.terminalScreenTestInput = screen.terminalScreenTestInput[count:]
	return count
}

// A CX program reads the size and the keys of a terminal a host supplies.
func TestFunctionalTerminalScreenHost(t *testing.T) {
	screen := &terminalScreenTest{terminalScreenTestInput: []byte("\x1b[A\x1b[Dq")}
	terminal.ScreenSet(screen)
	defer terminal.ScreenSet(terminalos.ScreenNew())
	compileRunSources(t, []string{"keys.cx"}, []string{`package main

import "sys/os"

func main() {
	var columns i32
	var rows i32
	columns, rows = os.TerminalSizeGet()
	printf("%d %d %v\n", columns, rows, os.TerminalRawSet(true))
	var key i32 = os.TerminalKeyRead()
	for key != 113 {
		if key >= 0 {
			printf("key %d\n", key)
		}
		key = os.TerminalKeyRead()
	}
	printf("%d %v\n", os.TerminalKeyRead(), os.TerminalRawSet(false))
}
`})
	astbuild.AST.ProgramLibrariesEnabled[opcodetable.LibraryCodeTerminal] = true
	var code int32
	printed := captureStdout(t, func() { code = core.ExecutorRun(astbuild.AST, core.ExecutorOld, nil) })
	if want := "100 30 true\nkey 256\nkey 259\n-1 true\n"; code != 0 || printed != want || screen.terminalScreenTestRaw {
		t.Fatalf("code %d, printed %q, want %q, raw %v", code, printed, want, screen.terminalScreenTestRaw)
	}
}
