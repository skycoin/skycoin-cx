package cx

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-library-terminal"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t1-cx-library-terminalos"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	core "github.com/skycoin/skycoin-cx/t5-cx-runtime-core"
)

// terminalScreenRecorder is an 80 by 24 terminal that records the control
// sequences a program writes and hands out its input in the chunks given.
type terminalScreenRecorder struct {
	terminalScreenRecorderWritten bytes.Buffer
	terminalScreenRecorderRaw     bool
	terminalScreenRecorderInput   [][]byte
}

func (screen *terminalScreenRecorder) ScreenSizeGet() (int32, int32) { return 80, 24 }
func (screen *terminalScreenRecorder) ScreenWrite(sequence []byte) {
	screen.terminalScreenRecorderWritten.Write(sequence)
}
func (screen *terminalScreenRecorder) ScreenRawSet(raw bool) bool {
	screen.terminalScreenRecorderRaw = raw
	return true
}
func (screen *terminalScreenRecorder) ScreenInputRead(buffer []byte) int {
	if len(screen.terminalScreenRecorderInput) == 0 {
		return 0
	}
	count := copy(buffer, screen.terminalScreenRecorderInput[0])
	screen.terminalScreenRecorderInput = screen.terminalScreenRecorderInput[1:]
	return count
}

// terminalScreenKeyCount is the number of keys the program reads, two more
// than the input holds.
const terminalScreenKeyCount = 38

// TestFunctionalTerminalScreenSequencesAndKeys runs a CX program on a host
// terminal. The screen functions write their control sequences, raw mode
// reaches the terminal, and the keys of the input, cursor, editing and
// function keys, a lone escape and unknown sequences, decode in order.
func TestFunctionalTerminalScreenSequencesAndKeys(t *testing.T) {
	screen := &terminalScreenRecorder{terminalScreenRecorderInput: [][]byte{
		[]byte("a\x1b[A\x1b[B\x1bOC\x1b[D"),
		[]byte("\x1b[3~\x1b[5~\x1b[6~\x1b[H\x1b[4~\x1bOP\x1b[15~\x1b[24~\x1b[1;5A"),
		[]byte("\x1b"),
		[]byte("\x1b[9z\r\x7f"),
		[]byte("\x1bOS\x1bO5~\x1b[1;2;3;4A"),
	}}
	terminal.ScreenSet(screen)
	defer terminal.ScreenSet(terminalos.ScreenNew())
	source := fmt.Sprintf(`package main

import "sys/os"

func main() {
	var columns i32
	var rows i32
	columns, rows = os.TerminalSizeGet()
	printf("size %%d %%d\n", columns, rows)
	os.TerminalClear()
	os.TerminalCursorMove(0, 0)
	os.TerminalCursorMove(79, 23)
	os.TerminalCursorMove(-3, -1)
	os.TerminalCursorVisibleSet(false)
	os.TerminalCursorVisibleSet(true)
	os.TerminalStyleSet(-1, -1, 0)
	os.TerminalStyleSet(196, 21, 1 + 8 + 32)
	os.TerminalStyleSet(256, 7, 2 + 4 + 16)
	printf("raw %%v\n", os.TerminalRawSet(true))
	var index i32
	for index = 0; index < %d; index++ {
		printf("key %%d\n", os.TerminalKeyRead())
	}
	printf("cooked %%v\n", os.TerminalRawSet(false))
}
`, terminalScreenKeyCount)
	compileRunSources(t, []string{"screen.cx"}, []string{source})
	astbuild.AST.ProgramLibrariesEnabled[opcodetable.LibraryCodeTerminal] = true
	var code int32
	printed := captureStdout(t, func() { code = core.ExecutorRun(astbuild.AST, core.ExecutorOld, nil) })

	keys := []int32{'a', terminal.KeyUp, terminal.KeyDown, terminal.KeyRight, terminal.KeyLeft, terminal.KeyDelete,
		terminal.KeyPageUp, terminal.KeyPageDown, terminal.KeyHome, terminal.KeyEnd, terminal.KeyFunction1,
		terminal.KeyFunction1 + 4, terminal.KeyFunction1 + 11, terminal.KeyUp, 0x1b, 0x1b, '[', '9', 'z', '\r', 0x7f,
		terminal.KeyFunction1 + 3, 0x1b, 'O', '5', '~', 0x1b, '[', '1', ';', '2', ';', '3', ';', '4', 'A',
		terminal.KeyNone, terminal.KeyNone}
	var want strings.Builder
	want.WriteString("size 80 24\nraw true\n")
	for _, key := range keys {
		fmt.Fprintf(&want, "key %d\n", key)
	}
	want.WriteString("cooked true\n")
	if code != 0 || printed != want.String() {
		t.Errorf("code %d, printed\n%s\nwant\n%s", code, printed, want.String())
	}
	sequences := "\x1b[2J\x1b[H\x1b[1;1H\x1b[24;80H\x1b[1;1H\x1b[?25l\x1b[?25h\x1b[0m\x1b[0;1;4;7;38;5;196;48;5;21m\x1b[0;2;3;5;48;5;7m"
	if written := screen.terminalScreenRecorderWritten.String(); written != sequences {
		t.Errorf("written %q, want %q", written, sequences)
	}
	if screen.terminalScreenRecorderRaw {
		t.Error("raw mode is still set on the terminal")
	}
}
