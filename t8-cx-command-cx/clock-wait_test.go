package cx

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

// clockWaitSource waits in the start value of a global, in main and in a call.
const clockWaitSource = `package main

import "sys/cx_host_abi"

func waitMilliseconds(milliseconds i64) (error i64) {
	error = cx_host_abi.clock_monotonic_nanoseconds_wait(milliseconds * 1000000L)
}

var initError i64 = waitMilliseconds(20L)

func main() {
	global initError
	var start i64
	var end i64
	var error i64
	printf("init %d\n", initError)
	for i := 0; i < 3; i++ {
		start, error = cx_host_abi.clock_monotonic_nanoseconds_read()
		error = waitMilliseconds(30L)
		end, error = cx_host_abi.clock_monotonic_nanoseconds_read()
		printf("%d waited %v\n", i, end - start >= 30000000L)
	}
	error = cx_host_abi.clock_monotonic_nanoseconds_wait(-5L)
	printf("error %d\n", error)
}
`

const clockWaitOutput = "init 0\n0 waited true\n1 waited true\n2 waited true\nerror 2\n"

// clockWaitProgramCompile returns the compiled source with a plan for executor.
func clockWaitProgramCompile(t *testing.T, source string, executor ast.CompileTargetExecutorName, stdout *bytes.Buffer) (*ast.CXProgram, programrun.ExecutorRunPlan) {
	t.Helper()
	initProgram()
	compileRunSources(t, []string{"wait.cx"}, []string{source})
	prgrm := astbuild.AST
	prgrm.ProgramStdoutWriter = stdout
	for _, library := range []int{opcodetable.LibraryCodeClock, opcodetable.LibraryCodeHostAbi} {
		prgrm.ProgramLibrariesEnabled[library] = true
		prgrm.ProgramOperationsEnabled.OpcodeSetLibraryAdd(library)
	}
	return prgrm, programrun.ExecutorRunPlanBuild(prgrm, executor)
}

// The caller gets the run back at each wait of main and goes on with it, and
// a call before the time is over waits for the rest, on both loops.
func TestFunctionalClockWaitProgress(t *testing.T) {
	for _, executor := range []ast.CompileTargetExecutorName{programrun.ExecutorOld, programrun.ExecutorVm} {
		t.Run(string(executor), func(t *testing.T) {
			var stdout bytes.Buffer
			prgrm, plan := clockWaitProgramCompile(t, clockWaitSource, executor, &stdout)
			progress := programrun.ExecutorRunProgressStart(prgrm, &plan, nil)
			waitCount := 0
			for {
				code, ended := progress.ExecutorRunProgressContinue()
				if ended {
					if code != valuetypes.CXSuccess || progress.ExecutorRunProgressWaitNanosecondsRead() != 0 {
						t.Errorf("exit code %d", code)
					}
					break
				}
				if state := prgrm.CxRunState.CxRunStateCodeRead(); state != runstate.CxRunStateCodeTimeWait {
					t.Errorf("state %q in a wait", runstate.CxRunStateCodeNameOf(state))
				}
				waitCount++
				if waitCount%2 == 0 {
					time.Sleep(time.Duration(progress.ExecutorRunProgressWaitNanosecondsRead()))
				}
			}
			if stdout.String() != clockWaitOutput {
				t.Errorf("printed %q", stdout.String())
			}
			// *init of the old loop waits in place.
			if want := map[ast.CompileTargetExecutorName]int{programrun.ExecutorOld: 3, programrun.ExecutorVm: 4}[executor]; waitCount != want {
				t.Errorf("%d waits, want %d", waitCount, want)
			}
		})
	}
}

// A caller that waits itself loses no time inside the run, and it ends a run in
// the middle of a long wait.
func TestFunctionalClockWaitProgressStop(t *testing.T) {
	for _, executor := range []ast.CompileTargetExecutorName{programrun.ExecutorOld, programrun.ExecutorVm} {
		t.Run(string(executor), func(t *testing.T) {
			var stdout bytes.Buffer
			prgrm, plan := clockWaitProgramCompile(t, "package main\n\nimport \"sys/cx_host_abi\"\n\nfunc main() {\n\tprintf(\"before\\n\")\n\terror := cx_host_abi.clock_monotonic_nanoseconds_wait(3600000000000L)\n\tprintf(\"after\\n\")\n}\n", executor, &stdout)
			progress := programrun.ExecutorRunProgressStart(prgrm, &plan, nil)
			if _, ended := progress.ExecutorRunProgressContinue(); ended {
				t.Fatal("the run ended")
			}
			if rest := progress.ExecutorRunProgressWaitNanosecondsRead(); rest < int64(59*time.Minute) {
				t.Errorf("%d ns left of an hour", rest)
			}
			if stdout.String() != "before\n" {
				t.Errorf("printed %q before the wait", stdout.String())
			}
			prgrm.ProgramStopRequest()
			code, ended := progress.ExecutorRunProgressContinue()
			if !ended || code != valuetypes.CXRuntimeStopped || stdout.String() != "before\n" {
				t.Errorf("exit code %d, ended %t, printed %q", code, ended, stdout.String())
			}
			if state := prgrm.CxRunState.CxRunStateCodeRead(); state != runstate.CxRunStateCodeEndedStopRequest {
				t.Errorf("state %q after the stop", runstate.CxRunStateCodeNameOf(state))
			}
		})
	}
}

// ProgramRun waits in place. Another goroutine reads time-wait and stops the
// run during it.
func TestFunctionalClockWaitProgramRunStop(t *testing.T) {
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			dir := t.TempDir()
			program := programRunTestProgramWrite(t, dir, "wait.cx", "package main\n\nimport \"sys/cx_host_abi\"\n\nfunc main() {\n\terror := cx_host_abi.clock_monotonic_nanoseconds_wait(3600000000000L)\n}\n")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var reader ProgramRunStateReader
			ended := make(chan int, 1)
			go func() {
				ended <- ProgramRun([]string{"--executor=" + executor, "--enable=clock", "--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStopContext: ctx, ProgramRunOptionsStateReader: &reader})
			}()
			programRunStateWait(t, &reader, runstate.CxRunStateCodeTimeWait)
			cancel()
			if code := <-ended; code != valuetypes.CXRuntimeStopped {
				t.Errorf("exit code %d", code)
			}
			programRunStateWait(t, &reader, runstate.CxRunStateCodeEndedStopRequest)
		})
	}
}

// Each loop replays the record of the other one with the same output.
func TestIntegrationClockWaitReplayEqual(t *testing.T) {
	program := hostAbiProgramWrite(t, clockWaitSource)
	for _, executor := range []string{"old", "vm"} {
		record := filepath.Join(t.TempDir(), "run.hostabi")
		if recorded, code := hostAbiFileRun(t, t.TempDir(), program, "--executor="+executor, "--enable=clock", "--host-abi-record="+record); code != valuetypes.CXSuccess || recorded != clockWaitOutput {
			t.Fatalf("%s: exit %d\n%s", executor, code, recorded)
		}
		for _, replayExecutor := range []string{"old", "vm"} {
			if replayed, code := hostAbiFileRun(t, t.TempDir(), program, "--executor="+replayExecutor, "--enable=clock", "--host-abi-replay="+record); code != valuetypes.CXSuccess || replayed != clockWaitOutput {
				t.Errorf("%s of %s: exit %d\n%s", replayExecutor, executor, code, replayed)
			}
		}
	}
}

// timeSleepSource measures with the wall clock, which moves in steps on Windows.
const timeSleepSource = `package main

import "sys/time"

func main() {
	start := time.UnixNano()
	time.Sleep(30)
	printf("slept %v\n", time.UnixNano() - start >= 25000000L)
	time.Sleep(-1)
	time.Sleep(0)
	time.Sleep(3600000)
	printf("after an hour\n")
}
`

// time.Sleep gives the run back to the caller and a stop ends it. A negative
// time and 0 do not wait.
func TestFunctionalClockWaitTimeSleep(t *testing.T) {
	for _, executor := range []ast.CompileTargetExecutorName{programrun.ExecutorOld, programrun.ExecutorVm} {
		t.Run(string(executor), func(t *testing.T) {
			var stdout bytes.Buffer
			prgrm, plan := clockWaitProgramCompile(t, timeSleepSource, executor, &stdout)
			progress := programrun.ExecutorRunProgressStart(prgrm, &plan, nil)
			for _, maximum := range []time.Duration{30 * time.Millisecond, time.Hour} {
				if _, ended := progress.ExecutorRunProgressContinue(); ended {
					t.Fatal("the run ended")
				}
				if rest := time.Duration(progress.ExecutorRunProgressWaitNanosecondsRead()); rest > maximum || maximum == time.Hour && rest < 59*time.Minute {
					t.Errorf("%s left of %s", rest, maximum)
				}
			}
			prgrm.ProgramStopRequest()
			if code, ended := progress.ExecutorRunProgressContinue(); !ended || code != valuetypes.CXRuntimeStopped || stdout.String() != "slept true\n" {
				t.Errorf("exit code %d, ended %t, printed %q", code, ended, stdout.String())
			}
		})
	}
}
