package cx

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
)

// The counts of a run name each state it entered on both loops, and the time
// of a wait is the time that the host held the program.
func TestFunctionalRunStateProfile(t *testing.T) {
	const holdNanoseconds = int64(50 * time.Millisecond)
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			dir := t.TempDir()
			program := programRunTestProgramWrite(t, dir, "profile.cx", `package main

import "sys/osproc"
import "sys/time"

func main() {
	var now i64
	for i := 0; i < 10; i++ {
		now = time.UnixNano()
	}
	var text str
	for i := 0; i < 20000; i++ {
		text = sprintf("%d %s", i, "garbage of the heap that the collector takes away again")
	}
	var runError i32
	var exitCode i32
	var output str
	runError, exitCode, output = osproc.Run("held", 0, 0, "")
	printf("%s\n", text)
}
`)
			reader := ProgramRunStateReader{ProgramRunStateReaderCounted: true}
			var stdout, stderr bytes.Buffer
			code := ProgramRun([]string{"--executor=" + executor, "--heap-initial=64K", "--enable=clock,osproc", "--sandbox=" + dir, program}, ProgramRunOptions{
				ProgramRunOptionsStdoutWriter: &stdout, ProgramRunOptionsStderrWriter: &stderr, ProgramRunOptionsStateReader: &reader,
				ProgramRunOptionsOsprocCommandRun: func([]byte, int32, int32, []byte) (int32, int32, []byte) {
					time.Sleep(time.Duration(holdNanoseconds))
					return 0, 0, nil
				},
			})
			if code != 0 {
				t.Fatalf("exit code %d: %s%s", code, stdout.String(), stderr.String())
			}
			for state, want := range map[runstate.CxRunStateCode]uint64{
				runstate.CxRunStateCodeNotStarted:         1,
				runstate.CxRunStateCodeHostCommandExecute: 10,
				runstate.CxRunStateCodeHostAnswerWait:     1,
				runstate.CxRunStateCodeEndedReturn:        1,
			} {
				if entryCount, _ := reader.ProgramRunStateReaderCountRead(state); entryCount != want {
					t.Errorf("%s entered %d times, want %d", runstate.CxRunStateCodeNameOf(state), entryCount, want)
				}
			}
			if entryCount, nanoseconds := reader.ProgramRunStateReaderCountRead(runstate.CxRunStateCodeHeapCollect); entryCount == 0 || nanoseconds == 0 {
				t.Errorf("heap-collect entered %d times for %d ns", entryCount, nanoseconds)
			}
			if _, nanoseconds := reader.ProgramRunStateReaderCountRead(runstate.CxRunStateCodeHostAnswerWait); nanoseconds < holdNanoseconds {
				t.Errorf("host-answer-wait for %d ns, want at least %d", nanoseconds, holdNanoseconds)
			}
			var printed bytes.Buffer
			runStateProfilePrint(&printed, reader.programRunStateReaderState.Load())
			if !strings.Contains(printed.String(), "run host-command-execute : 10 times, ") || strings.Contains(printed.String(), "input-wait") {
				t.Errorf("printed %q", printed.String())
			}
		})
	}
}

// A run without counts reads no clock and gives 0.
func TestFunctionalRunStateProfileOff(t *testing.T) {
	dir := t.TempDir()
	program := programRunTestProgramWrite(t, dir, "off.cx", "package main\n\nfunc main() {\n}\n")
	var reader ProgramRunStateReader
	ProgramRun([]string{"--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStateReader: &reader})
	if entryCount, nanoseconds := reader.ProgramRunStateReaderCountRead(runstate.CxRunStateCodeInstructionsExecute); entryCount != 0 || nanoseconds != 0 {
		t.Errorf("%d times, %d ns", entryCount, nanoseconds)
	}
}
