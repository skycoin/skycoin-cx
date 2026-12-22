package cx

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// programRunTerminalSource prints the size of its screen, then its argument
// and its line of input until it reads the key q, and leaves raw mode set.
const programRunTerminalSource = `package main

import "sys/os"

func main() {
	var argument [16]ui8
	var line [16]ui8
	var length i32 = os.ArgRead(0, argument)
	var lineLength i32 = os.InputLineRead(line)
	var columns i32
	var rows i32
	columns, rows = os.TerminalSizeGet()
	printf("size %d %d raw %v\n", columns, rows, os.TerminalRawSet(true))
	for os.TerminalKeyRead() != 113 {
		length = length + 0
	}
	printf("argument %d %d line %d %d\n", length, ui8.i32(argument[0]), lineLength, ui8.i32(line[0]))
}
`

// programRunTerminalScreen is a screen with one key, which it gives once
// every screen of the test is in raw mode.
type programRunTerminalScreen struct {
	programRunTerminalScreenColumns int32
	programRunTerminalScreenRaw     atomic.Bool
	programRunTerminalScreensRaw    *atomic.Int32
}

func (screen *programRunTerminalScreen) ScreenSizeGet() (int32, int32) {
	return screen.programRunTerminalScreenColumns, 24
}
func (screen *programRunTerminalScreen) ScreenWrite([]byte) {}
func (screen *programRunTerminalScreen) ScreenRawSet(raw bool) bool {
	if raw && !screen.programRunTerminalScreenRaw.Swap(raw) {
		screen.programRunTerminalScreensRaw.Add(1)
	}
	screen.programRunTerminalScreenRaw.Store(raw)
	return true
}
func (screen *programRunTerminalScreen) ScreenInputRead(buffer []byte) int {
	if screen.programRunTerminalScreensRaw.Load() < programRunTerminalPrograms {
		return 0
	}
	return copy(buffer, "q")
}

// programRunTerminalPrograms is how many programs draw at the same time.
const programRunTerminalPrograms = 3

// Programs with a screen run at the same time, each with its own arguments,
// input, screen and keys. None gets a key before all of them run.
func TestFunctionalProgramRunTerminal(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), programRunNetDeadline)
	defer cancel()
	program := programRunTestProgramWrite(t, t.TempDir(), "screen.cx", programRunTerminalSource)
	var raw atomic.Int32
	ended := make(chan string)
	for index := range programRunTerminalPrograms {
		go func() {
			screen := &programRunTerminalScreen{programRunTerminalScreenColumns: int32(80 + index), programRunTerminalScreensRaw: &raw}
			var output bytes.Buffer
			argument := strings.Repeat(string(rune('a'+index)), index+1)
			code := ProgramRun([]string{"--enable=terminal", program, "++" + argument}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &output, ProgramRunOptionsStderrWriter: &output, ProgramRunOptionsStdinReader: strings.NewReader(argument + argument + "\n"), ProgramRunOptionsScreen: screen, ProgramRunOptionsStopContext: ctx})
			want := fmt.Sprintf("size %d 24 raw true\nargument %d %d line %d %d\n", 80+index, index+1, 'a'+index, 2*(index+1), 'a'+index)
			if code != valuetypes.CXSuccess || output.String() != want || screen.programRunTerminalScreenRaw.Load() {
				ended <- fmt.Sprintf("program %d returned %d, printed %q, want %q, raw %v", index, code, output.String(), want, screen.programRunTerminalScreenRaw.Load())
				return
			}
			ended <- ""
		}()
	}
	for range programRunTerminalPrograms {
		if problem := <-ended; problem != "" {
			t.Error(problem)
		}
	}
}

// programRunExtensionBlock holds each toyblock.Wait until it is closed, and
// programRunExtensionRunning receives a value at the start of each.
var (
	programRunExtensionRegisterOnce sync.Once
	programRunExtensionBlock        chan struct{}
	programRunExtensionRunning      = make(chan struct{}, 4)
	programRunExtensionRunEnds      atomic.Int32
)

// While a program that calls a registered library runs, a program without one
// runs beside it and leaves the library open, a second one waits, and a stop
// ends the wait of a third.
func TestFunctionalProgramRunExtensionBesideNet(t *testing.T) {
	programRunExtensionBlock = make(chan struct{})
	programRunExtensionRegisterOnce.Do(func() {
		if err := extension.LibraryRegister(extension.Library{LibraryName: "toyblock", LibraryRunEnd: func() { programRunExtensionRunEnds.Add(1) }, LibraryFunctions: []extension.Function{{
			FunctionName: "toyblock.Wait",
			FunctionRun: func(*ast.CXProgram, []ast.CXValue, []ast.CXValue) {
				programRunExtensionRunning <- struct{}{}
				<-programRunExtensionBlock
			},
		}}}); err != nil {
			t.Fatal(err)
		}
	})
	program := programRunTestProgramWrite(t, t.TempDir(), "block.cx", "package main\n\nimport \"sys/toyblock\"\n\nfunc main() {\n\ttoyblock.Wait()\n\ttoyblock.Wait()\n}\n")
	run := func(ctx context.Context) chan int {
		code := make(chan int, 1)
		go func() {
			var output bytes.Buffer
			code <- ProgramRun([]string{"--enable=toyblock", program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &output, ProgramRunOptionsStderrWriter: &output, ProgramRunOptionsStopContext: ctx})
		}()
		return code
	}
	codeWait := func(code chan int, want int) {
		t.Helper()
		select {
		case ended := <-code:
			if ended != want {
				t.Errorf("returned %d, want %d", ended, want)
			}
		case <-time.After(programRunNetDeadline):
			t.Error("the program did not end")
		}
	}
	first := run(context.Background())
	<-programRunExtensionRunning
	runEnds := programRunExtensionRunEnds.Load()

	server := programRunNetProcessStart(t, "vm", programRunNetServerSource('n'))
	programRunNetAnswer(t, programRunNetDial(t, server.programRunNetProcessPort(t)), 'n')
	server.programRunNetProcessStop()
	server.programRunNetProcessEnd(t, valuetypes.CXRuntimeStopped)
	if ended := programRunExtensionRunEnds.Load(); ended != runEnds {
		t.Error("the end of a program without the library closed the library")
	}

	second := run(context.Background())
	stopped, stop := context.WithCancel(context.Background())
	third := run(stopped)
	time.AfterFunc(100*time.Millisecond, stop)
	codeWait(third, valuetypes.CXRuntimeStopped)
	if len(programRunExtensionRunning) != 0 {
		t.Error("two programs ran the library at once")
	}
	close(programRunExtensionBlock)
	codeWait(first, valuetypes.CXSuccess)
	codeWait(second, valuetypes.CXSuccess)
	for len(programRunExtensionRunning) > 0 {
		<-programRunExtensionRunning
	}
}
