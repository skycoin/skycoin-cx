//go:build !nocxos

package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	hosttrace "github.com/skycoin/skycoin-cx/t1-cx-runtime-hosttrace"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	fileopcodes "github.com/skycoin/skycoin-cx/t5-cx-library-fileopcodes"
)

// Without --trace nothing wraps the provider or watches osproc, so a run
// that is not traced runs no trace code (docs/Requirements.md 14).
func TestTraceOffWrapsNothing(t *testing.T) {
	prgrm := &ast.CXProgram{}
	stop, problem := traceStart(prgrm, "")
	defer stop()
	if problem != "" || prgrm.ProgramHostProvider != nil || fileopcodes.OsprocLibrary.OsprocLibraryTraceSink != nil {
		t.Fatalf("traceStart without a file: problem %q, provider %T, osproc sink %T", problem, prgrm.ProgramHostProvider, fileopcodes.OsprocLibrary.OsprocLibraryTraceSink)
	}
}

func TestTraceOnWrapsTheProvider(t *testing.T) {
	prgrm := &ast.CXProgram{}
	stop, problem := traceStart(prgrm, filepath.Join(t.TempDir(), "trace.txt"))
	if problem != "" {
		t.Fatal(problem)
	}
	if _, wrapped := prgrm.ProgramHostProvider.(*hosttrace.TraceProvider); !wrapped || fileopcodes.OsprocLibrary.OsprocLibraryTraceSink == nil {
		t.Fatalf("traceStart with a file: provider %T, osproc sink %T", prgrm.ProgramHostProvider, fileopcodes.OsprocLibrary.OsprocLibraryTraceSink)
	}
	stop()
	if fileopcodes.OsprocLibrary.OsprocLibraryTraceSink != nil {
		t.Fatal("the osproc sink is still set after the trace stopped")
	}
}

// A traced run prints what an untraced run prints, and its trace has a
// line for each file command and osproc run, with the content of a
// written file before and after.
func TestTraceRunWritesFileAndProcLines(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program runs sh")
	}
	dir := t.TempDir()
	program := filepath.Join(dir, "trace.cx")
	source := `package main

import "sys/os"
import "sys/osproc"
import "sys/string"

func main() {
	var h i32 = os.Create("out.txt")
	var written bool = os.WriteUI8Slice(h, string.BytesOfString("new\n"))
	var closed bool = os.Close(h)
	text, found := os.ReadAllText("out.txt")
	printf("%s", text)
	runError, code, output := osproc.Run("sh -c 'echo hi; exit 3'", 0, 0, ".")
	printf("%s", output)
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(arguments ...string) string {
		if err := os.WriteFile(filepath.Join(dir, "out.txt"), []byte("old\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], append(append([]string{"--enable=file,osproc", "--sandbox", dir}, arguments...), program)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("cx %v: %v\n%s", arguments, err, out)
		}
		return string(out)
	}
	untraced := run()
	tracePath := filepath.Join(dir, "trace.txt")
	if traced := run("--trace", tracePath); traced != untraced || traced != "new\nhi\n" {
		t.Fatalf("traced run printed %q, untraced %q", traced, untraced)
	}
	content, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	want := []string{
		"file\tFileOpen\t0\t0\t2\t0\tout.txt",
		"file\tFileWrite\t0\t0\t0\t4\tout.txt",
		"file\tFileClose\t0\t0\t0\t0\tout.txt\ttrue\told\\n\tnew\\n",
		"file\tFileRead\t0\t-\t0\t4\tout.txt",
		"proc\t0\t3\tsh -c 'echo hi; exit 3'\t.\thi\\n\t",
	}
	if hosttrace.TraceHeaderText(lines[0]+"\n") != hosttrace.TraceTextHeader || len(lines) != len(want)+1 {
		t.Fatalf("trace:\n%s", content)
	}
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if got := strings.Join(append(fields[:1:1], fields[4:]...), "\t"); got != want[i] {
			t.Errorf("line %d is %q, want %q", i+1, got, want[i])
		}
	}
}
