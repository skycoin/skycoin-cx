package cx

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// programRunLoopSource prints once and then counts forever without a host
// call, so only the stop of its run can end it.
const programRunLoopSource = `package main

func main() {
	printf("started\n")
	var count i64
	for true {
		count = count + 1L
	}
	printf("%d\n", count)
}
`

// programRunTestProgramWrite writes source to name in dir and returns its path.
func programRunTestProgramWrite(t *testing.T, dir string, name string, source string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// A pure compute loop stops when the stop context of its run is done, on
// both loops, with CXRuntimeStopped, its output so far and no error line.
func TestFunctionalProgramRunStopContext(t *testing.T) {
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			dir := t.TempDir()
			program := programRunTestProgramWrite(t, dir, "loop.cx", programRunLoopSource)
			ctx, cancel := context.WithCancel(context.Background())
			timer := time.AfterFunc(200*time.Millisecond, cancel)
			defer timer.Stop()
			var stdout, stderr bytes.Buffer
			code := ProgramRun([]string{"--executor=" + executor, "--sandbox=" + dir, program}, ProgramRunOptions{
				ProgramRunOptionsStdoutWriter: &stdout,
				ProgramRunOptionsStderrWriter: &stderr,
				ProgramRunOptionsStopContext:  ctx,
			})
			if code != valuetypes.CXRuntimeStopped {
				t.Fatalf("ProgramRun returned %d, want %d, stdout %q, stderr %q", code, valuetypes.CXRuntimeStopped, stdout.String(), stderr.String())
			}
			if got := stdout.String(); got != "started\n" {
				t.Errorf("stdout %q, want %q", got, "started\n")
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr %q, want none", stderr.String())
			}
		})
	}
}

// programRunCountSource prints the running sums of 1 to limit, one line per
// step, with name in front, so two runs that mix state or output differ.
func programRunCountSource(name string, limit int) string {
	return fmt.Sprintf(`package main

func main() {
	var sum i32
	for i := 1; i <= %d; i++ {
		sum = sum + i
		printf("%s %%d %%d\n", i, sum)
	}
}
`, limit, name)
}

func programRunCountOutput(name string, limit int) string {
	var output strings.Builder
	sum := 0
	for i := 1; i <= limit; i++ {
		sum += i
		fmt.Fprintf(&output, "%s %d %d\n", name, i, sum)
	}
	return output.String()
}

// Runs of different programs on several goroutines at once, on both loops,
// each print their own output to their own writers.
func TestFunctionalProgramRunConcurrent(t *testing.T) {
	dir := t.TempDir()
	type programRunCase struct {
		path   string
		output string
	}
	var cases []programRunCase
	for index, limit := range []int{3000, 4000, 5000} {
		name := fmt.Sprintf("program%d", index)
		cases = append(cases, programRunCase{programRunTestProgramWrite(t, dir, name+".cx", programRunCountSource(name, limit)), programRunCountOutput(name, limit)})
	}
	var wait sync.WaitGroup
	for round := 0; round < 2; round++ {
		for _, executor := range []string{"old", "vm"} {
			for _, run := range cases {
				wait.Add(1)
				go func() {
					defer wait.Done()
					var stdout, stderr bytes.Buffer
					code := ProgramRun([]string{"--executor=" + executor, "--sandbox=" + dir, run.path}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &stdout, ProgramRunOptionsStderrWriter: &stderr})
					if code != valuetypes.CXSuccess || stderr.Len() != 0 {
						t.Errorf("%s on %s returned %d, stderr %q", run.path, executor, code, stderr.String())
					}
					if stdout.String() != run.output {
						t.Errorf("%s on %s printed %d bytes that differ from the %d expected", run.path, executor, stdout.Len(), len(run.output))
					}
				}()
			}
		}
	}
	wait.Wait()
}

// Runs that call osproc.Run on several goroutines at once each get the
// answer of their own runner, on both loops.
func TestFunctionalProgramRunConcurrentOsproc(t *testing.T) {
	dir := t.TempDir()
	program := programRunTestProgramWrite(t, dir, "embedded.cx", programRunTestSource)
	var wait sync.WaitGroup
	for index := 0; index < 8; index++ {
		executor := []string{"old", "vm"}[index%2]
		wait.Add(1)
		go func() {
			defer wait.Done()
			answerText := fmt.Sprintf("answer %d\n", index)
			answer := func(command []byte, outputSizeMaxBytes int32, timeoutMilliseconds int32, directory []byte) (int32, int32, []byte) {
				return 0, int32(index), []byte(answerText)
			}
			var stdout, stderr bytes.Buffer
			code := ProgramRun([]string{"--enable=osproc", "--executor=" + executor, "--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &stdout, ProgramRunOptionsStderrWriter: &stderr, ProgramRunOptionsOsprocCommandRun: answer})
			if want := fmt.Sprintf("before\n0 %d %s", index, answerText); code != 7 || stdout.String() != want || stderr.Len() != 0 {
				t.Errorf("run %d on %s returned %d, stdout %q, want %q, stderr %q", index, executor, code, stdout.String(), want, stderr.String())
			}
		}()
	}
	wait.Wait()
}

// A run that never ends does not hold up another run, on either loop, so
// the runs do not take turns.
func TestFunctionalProgramRunBesideEndlessRun(t *testing.T) {
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			dir := t.TempDir()
			loop := programRunTestProgramWrite(t, dir, "loop.cx", programRunLoopSource)
			count := programRunTestProgramWrite(t, dir, "count.cx", programRunCountSource("beside", 100))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var loopStdout bytes.Buffer
			loopCode := make(chan int, 1)
			go func() {
				loopCode <- ProgramRun([]string{"--executor=" + executor, "--sandbox=" + dir, loop}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &loopStdout, ProgramRunOptionsStopContext: ctx})
			}()
			countCode := make(chan int, 1)
			var stdout bytes.Buffer
			go func() {
				countCode <- ProgramRun([]string{"--executor=" + executor, "--sandbox=" + dir, count}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &stdout})
			}()
			select {
			case code := <-countCode:
				if code != valuetypes.CXSuccess || stdout.String() != programRunCountOutput("beside", 100) {
					t.Errorf("the run beside the endless one returned %d and printed %q", code, stdout.String())
				}
			case <-time.After(30 * time.Second):
				t.Error("the run waited for the endless run")
			}
			cancel()
			if code := <-loopCode; code != valuetypes.CXRuntimeStopped {
				t.Errorf("the endless run returned %d", code)
			}
		})
	}
}

// A stopped run leaves the next run of the process unchanged.
func TestFunctionalProgramRunAfterStop(t *testing.T) {
	dir := t.TempDir()
	loop := programRunTestProgramWrite(t, dir, "loop.cx", programRunLoopSource)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var discarded bytes.Buffer
	if code := ProgramRun([]string{"--sandbox=" + dir, loop}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &discarded, ProgramRunOptionsStopContext: ctx}); code != valuetypes.CXRuntimeStopped {
		t.Fatalf("the stopped run returned %d", code)
	}
	count := programRunTestProgramWrite(t, dir, "count.cx", programRunCountSource("after", 10))
	var stdout bytes.Buffer
	if code := ProgramRun([]string{"--sandbox=" + dir, count}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &stdout}); code != valuetypes.CXSuccess || stdout.String() != programRunCountOutput("after", 10) {
		t.Fatalf("the run after the stop returned %d and printed %q", code, stdout.String())
	}
}
