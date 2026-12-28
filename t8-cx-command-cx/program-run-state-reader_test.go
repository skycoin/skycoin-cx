package cx

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t2-cx-core-runstate"
)

// programRunStateWait reads the state of a run until it is code.
func programRunStateWait(t *testing.T, reader *ProgramRunStateReader, code runstate.CxRunStateCode) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for reader.ProgramRunStateReaderCodeRead() != code {
		if time.Now().After(deadline) {
			t.Fatalf("the run is in state %q, want %q", runstate.CxRunStateCodeNameOf(reader.ProgramRunStateReaderCodeRead()), runstate.CxRunStateCodeNameOf(code))
		}
		time.Sleep(100 * time.Microsecond)
	}
}

// programRunStateHeldWriter blocks each write until the test takes it.
type programRunStateHeldWriter chan []byte

func (writer programRunStateHeldWriter) Write(text []byte) (int, error) {
	writer <- bytes.Clone(text)
	return len(text), nil
}

// Another goroutine sees each wait of a run on both loops while the run
// stands in it, and the end of the run after it.
func TestFunctionalProgramRunStateReaderWaits(t *testing.T) {
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			dir := t.TempDir()
			program := programRunTestProgramWrite(t, dir, "waits.cx", `package main

import "sys/os"
import "sys/osproc"
import "sys/net"

func main() {
	printf("held\n")
	os.OutputFlush()
	var line [16]ui8
	var lineSizeBytes i32
	lineSizeBytes = os.InputLineRead(line)
	var runError i32
	var exitCode i32
	var output str
	runError, exitCode, output = osproc.Run("held", 0, 0, "")
	var count i32
	for true {
		count = net.Update(1000)
	}
}
`)
			stdin, stdinWriter := io.Pipe()
			stdout := make(programRunStateHeldWriter)
			osprocEnd := make(chan struct{})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var reader ProgramRunStateReader
			if code := reader.ProgramRunStateReaderCodeRead(); code != runstate.CxRunStateCodeNotStarted {
				t.Fatalf("state %d before the run", code)
			}
			ended := make(chan int, 1)
			var stderr bytes.Buffer
			go func() {
				ended <- ProgramRun([]string{"--executor=" + executor, "--enable=net,osproc,terminal", "--sandbox=" + dir, program}, ProgramRunOptions{
					ProgramRunOptionsStdinReader:  stdin,
					ProgramRunOptionsStdoutWriter: stdout,
					ProgramRunOptionsStderrWriter: &stderr,
					ProgramRunOptionsStopContext:  ctx,
					ProgramRunOptionsStateReader:  &reader,
					ProgramRunOptionsOsprocCommandRun: func([]byte, int32, int32, []byte) (int32, int32, []byte) {
						<-osprocEnd
						return 0, 0, nil
					},
				})
			}()
			select {
			case code := <-ended:
				t.Fatalf("the run ended with %d: %s", code, stderr.String())
			case <-time.After(300 * time.Millisecond):
			}
			programRunStateWait(t, &reader, runstate.CxRunStateCodeOutputWrittenWait)
			<-stdout
			programRunStateWait(t, &reader, runstate.CxRunStateCodeInputWait)
			if _, err := stdinWriter.Write([]byte("line\n")); err != nil {
				t.Fatal(err)
			}
			programRunStateWait(t, &reader, runstate.CxRunStateCodeHostAnswerWait)
			close(osprocEnd)
			time.Sleep(20 * time.Millisecond)
			programRunStateWait(t, &reader, runstate.CxRunStateCodeHostAnswerWait)
			cancel()
			<-ended
			programRunStateWait(t, &reader, runstate.CxRunStateCodeEndedStopRequest)
		})
	}
}

// The state after a run names how it ended, the same on both loops.
func TestFunctionalProgramRunStateReaderEnds(t *testing.T) {
	for _, end := range []struct {
		name string
		body string
		code runstate.CxRunStateCode
	}{
		{"return", `printf("done\n")`, runstate.CxRunStateCodeEndedReturn},
		{"test failed", `test(1, 2, "")`, runstate.CxRunStateCodeEndedReturn},
		{"exit", `os.Exit(3)`, runstate.CxRunStateCodeEndedExit},
		{"fault", "var zero i32\n\tprintf(\"%d\\n\", 1 / zero)", runstate.CxRunStateCodeEndedFault},
	} {
		for _, executor := range []string{"old", "vm"} {
			t.Run(end.name+" "+executor, func(t *testing.T) {
				dir := t.TempDir()
				program := programRunTestProgramWrite(t, dir, "end.cx", "package main\n\nimport \"sys/os\"\n\nfunc main() {\n\t"+end.body+"\n}\n")
				var reader ProgramRunStateReader
				var output bytes.Buffer
				ProgramRun([]string{"--executor=" + executor, "--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &output, ProgramRunOptionsStderrWriter: &output, ProgramRunOptionsStateReader: &reader})
				if code := reader.ProgramRunStateReaderCodeRead(); code != end.code {
					t.Errorf("state %q, want %q, output %q", runstate.CxRunStateCodeNameOf(code), runstate.CxRunStateCodeNameOf(end.code), output.String())
				}
			})
		}
	}
	t.Run("assert auto", func(t *testing.T) {
		dir := t.TempDir()
		program := programRunTestProgramWrite(t, dir, "end.cx", "package main\n\nfunc main() {\n\tpanicIf(true, \"stop\")\n}\n")
		var reader ProgramRunStateReader
		ProgramRun([]string{"--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: io.Discard, ProgramRunOptionsStderrWriter: io.Discard, ProgramRunOptionsStateReader: &reader})
		if code := reader.ProgramRunStateReaderCodeRead(); code != runstate.CxRunStateCodeEndedAssert {
			t.Errorf("state %q", runstate.CxRunStateCodeNameOf(code))
		}
	})
}
