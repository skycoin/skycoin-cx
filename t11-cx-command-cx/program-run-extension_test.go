package cx

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// The library toystate keeps one number per program and lets its programs run
// at once. The library toyturn keeps one number for the process.
var (
	programRunExtensionStateRegisterOnce sync.Once
	programRunExtensionStateLock         sync.Mutex
	programRunExtensionStateNumbers      = map[*ast.CXProgram]int32{}
	programRunExtensionStateGo           = map[int32]chan struct{}{}
	programRunExtensionStateHeld         = make(chan int32, 8)
	programRunExtensionStateEnded        = make(chan int32, 8)
	programRunExtensionTurnNumber        int32
)

// programRunExtensionStateHold reports that the program with number is held
// and waits for the test, or for the stop of the program.
func programRunExtensionStateHold(prgrm *ast.CXProgram, number int32) {
	programRunExtensionStateLock.Lock()
	hold := programRunExtensionStateGo[number]
	programRunExtensionStateLock.Unlock()
	programRunExtensionStateHeld <- number
	for !prgrm.ProgramStopRequested.Load() {
		select {
		case <-hold:
			return
		case <-time.After(time.Millisecond):
		}
	}
}

func programRunExtensionStateRegister(t *testing.T) {
	t.Helper()
	programRunExtensionStateRegisterOnce.Do(func() {
		for _, library := range []extension.Library{
			{
				LibraryName:               "toystate",
				LibraryProgramsConcurrent: true,
				LibraryProgramRunEnd: func(prgrm *ast.CXProgram) {
					programRunExtensionStateLock.Lock()
					defer programRunExtensionStateLock.Unlock()
					if number, found := programRunExtensionStateNumbers[prgrm]; found {
						delete(programRunExtensionStateNumbers, prgrm)
						programRunExtensionStateEnded <- number
					}
				},
				LibraryFunctions: []extension.Function{
					{FunctionName: "toystate.Set", FunctionInputs: "i32", FunctionRun: func(prgrm *ast.CXProgram, inputs []ast.CXValue, _ []ast.CXValue) {
						number := inputs[0].I32Get(prgrm)
						programRunExtensionStateLock.Lock()
						programRunExtensionStateNumbers[prgrm] = number
						programRunExtensionStateLock.Unlock()
						programRunExtensionStateHold(prgrm, number)
					}},
					{FunctionName: "toystate.Get", FunctionOutputs: "i32", FunctionRun: func(prgrm *ast.CXProgram, _ []ast.CXValue, outputs []ast.CXValue) {
						programRunExtensionStateLock.Lock()
						defer programRunExtensionStateLock.Unlock()
						outputs[0].I32Set(prgrm, programRunExtensionStateNumbers[prgrm])
					}},
				},
			},
			{
				LibraryName:   "toyturn",
				LibraryRunEnd: func() { programRunExtensionTurnNumber = 0 },
				LibraryFunctions: []extension.Function{
					{FunctionName: "toyturn.Set", FunctionInputs: "i32", FunctionRun: func(prgrm *ast.CXProgram, inputs []ast.CXValue, _ []ast.CXValue) {
						programRunExtensionTurnNumber += inputs[0].I32Get(prgrm)
						programRunExtensionStateHold(prgrm, programRunExtensionTurnNumber)
					}},
					{FunctionName: "toyturn.Get", FunctionOutputs: "i32", FunctionRun: func(prgrm *ast.CXProgram, _ []ast.CXValue, outputs []ast.CXValue) {
						outputs[0].I32Set(prgrm, programRunExtensionTurnNumber)
					}},
				},
			},
		} {
			if err := extension.LibraryRegister(library); err != nil {
				t.Fatal(err)
			}
		}
	})
}

// programRunExtensionStateStart runs a program that sets number in library,
// is held there, and prints the number it reads back. Its loop is where vm
// sees a stop.
func programRunExtensionStateStart(t *testing.T, library string, number int32) (process *programRunExtensionProcess) {
	t.Helper()
	programRunExtensionStateRegister(t)
	programRunExtensionStateLock.Lock()
	programRunExtensionStateGo[number] = make(chan struct{})
	programRunExtensionStateLock.Unlock()
	digits := strconv.Itoa(int(number))
	program := programRunTestProgramWrite(t, t.TempDir(), "state.cx", "package main\n\nimport \"sys/"+library+"\"\n\nfunc main() {\n\t"+library+".Set("+digits+")\n\tfor i := 0; i < 2; i++ {\n\t}\n\tprintf(\"%d\\n\", "+library+".Get())\n}\n")
	ctx, stop := context.WithCancel(context.Background())
	process = &programRunExtensionProcess{programRunExtensionProcessStop: stop, programRunExtensionProcessEnd: make(chan struct{})}
	go func() {
		defer close(process.programRunExtensionProcessEnd)
		process.programRunExtensionProcessCode = ProgramRun([]string{"--enable=" + library, program}, ProgramRunOptions{
			ProgramRunOptionsStdoutWriter: &process.programRunExtensionProcessOutput,
			ProgramRunOptionsStderrWriter: &process.programRunExtensionProcessOutput,
			ProgramRunOptionsStopContext:  ctx,
		})
	}()
	t.Cleanup(func() {
		stop()
		<-process.programRunExtensionProcessEnd
	})
	return process
}

// programRunExtensionStateHeldWait fails unless the program with number is the
// next one held.
func programRunExtensionStateHeldWait(t *testing.T, number int32) {
	t.Helper()
	select {
	case held := <-programRunExtensionStateHeld:
		if held != number {
			t.Fatalf("the program with %d is held, want %d", held, number)
		}
	case <-time.After(programRunNetDeadline):
		t.Fatalf("the program with %d waits for another program", number)
	}
}

// programRunExtensionStateRelease lets the held program with number go on.
func programRunExtensionStateRelease(number int32) {
	programRunExtensionStateLock.Lock()
	defer programRunExtensionStateLock.Unlock()
	close(programRunExtensionStateGo[number])
}

// Programs that call a library with a state per program run at once, beside a
// program of a library that takes turns, and the end or stop of one ends the
// state of that program only.
func TestFunctionalProgramRunExtensionProgramsConcurrent(t *testing.T) {
	turn := programRunExtensionStateStart(t, "toyturn", 1)
	programRunExtensionStateHeldWait(t, 1)
	first := programRunExtensionStateStart(t, "toystate", 2)
	programRunExtensionStateHeldWait(t, 2)
	second := programRunExtensionStateStart(t, "toystate", 3)
	programRunExtensionStateHeldWait(t, 3)

	first.programRunExtensionProcessStop()
	first.programRunExtensionProcessEndWait(t, valuetypes.CXRuntimeStopped, "")
	if ended := <-programRunExtensionStateEnded; ended != 2 {
		t.Errorf("the state of the program with %d ended, want 2", ended)
	}
	programRunExtensionStateRelease(3)
	second.programRunExtensionProcessEndWait(t, valuetypes.CXSuccess, "3\n")
	if ended := <-programRunExtensionStateEnded; ended != 3 {
		t.Errorf("the state of the program with %d ended, want 3", ended)
	}
	programRunExtensionStateRelease(1)
	turn.programRunExtensionProcessEndWait(t, valuetypes.CXSuccess, "1\n")
}

// Programs that call a library with one state for the process still take
// turns, and each finds the state the end of the one before cleared.
func TestFunctionalProgramRunExtensionProgramsTurn(t *testing.T) {
	first := programRunExtensionStateStart(t, "toyturn", 4)
	programRunExtensionStateHeldWait(t, 4)
	second := programRunExtensionStateStart(t, "toyturn", 5)
	select {
	case held := <-programRunExtensionStateHeld:
		t.Fatalf("the program with %d runs beside the first", held)
	case <-time.After(200 * time.Millisecond):
	}
	programRunExtensionStateRelease(4)
	first.programRunExtensionProcessEndWait(t, valuetypes.CXSuccess, "4\n")
	programRunExtensionStateHeldWait(t, 5)
	programRunExtensionStateRelease(5)
	second.programRunExtensionProcessEndWait(t, valuetypes.CXSuccess, "5\n")
}

// A library cannot ask for programs at once and for a run end that does not
// say which program ended.
func TestFunctionalExtensionLibraryRunEndConcurrent(t *testing.T) {
	if err := extension.LibraryRegister(extension.Library{LibraryName: "toyboth", LibraryProgramsConcurrent: true, LibraryRunEnd: func() {}}); err == nil {
		t.Error("the library was registered")
	}
}
