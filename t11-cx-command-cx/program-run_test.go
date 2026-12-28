package cx

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	hosttrace "github.com/skycoin/skycoin-cx/t1-cx-core-hosttrace"
)

// programRunTestSource prints, asks osproc.Run a command that no process
// answers, prints the answer and exits with 7 before its last print.
const programRunTestSource = `package main

import "sys/os"
import "sys/osproc"

func main() {
	printf("before\n")
	runError, code, output := osproc.Run("agent-client ask 'two words'", 0, 0, ".")
	printf("%d %d %s", runError, code, output)
	os.Exit(7)
	printf("after\n")
}
`

// ProgramRun writes the output of the program to its writers and not to
// os.Stdout, answers osproc.Run with the Go runner without starting a
// process, traces the answer as cx traces a process, and returns the code
// of os.Exit without ending the test process, on both loops.
func TestFunctionalProgramRunOutputOsprocExit(t *testing.T) {
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			dir := t.TempDir()
			program := filepath.Join(dir, "embedded.cx")
			if err := os.WriteFile(program, []byte(programRunTestSource), 0o644); err != nil {
				t.Fatal(err)
			}
			var commands []string
			answer := func(command []byte, outputSizeMaxBytes int32, timeoutMilliseconds int32, directory []byte) (int32, int32, []byte) {
				commands = append(commands, string(command)+" in "+string(directory))
				return 0, 5, []byte("answered\n")
			}
			processStdout, err := os.Create(filepath.Join(dir, "process-stdout"))
			if err != nil {
				t.Fatal(err)
			}
			savedStdout := os.Stdout
			os.Stdout = processStdout
			var stdout, stderr bytes.Buffer
			tracePath := filepath.Join(dir, "trace.txt")
			code := ProgramRun([]string{"--enable=osproc", "--executor=" + executor, "--sandbox=" + dir, "--trace=" + tracePath, program}, ProgramRunOptions{
				ProgramRunOptionsStdoutWriter:     &stdout,
				ProgramRunOptionsStderrWriter:     &stderr,
				ProgramRunOptionsOsprocCommandRun: answer,
			})
			os.Stdout = savedStdout
			if err := processStdout.Close(); err != nil {
				t.Fatal(err)
			}
			if code != 7 {
				t.Fatalf("ProgramRun returned %d, want 7, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
			if got, want := stdout.String(), "before\n0 5 answered\n"; got != want {
				t.Errorf("stdout %q, want %q", got, want)
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr %q, want none", stderr.String())
			}
			if leaked, err := os.ReadFile(filepath.Join(dir, "process-stdout")); err != nil || len(leaked) != 0 {
				t.Errorf("the run wrote %q to os.Stdout", leaked)
			}
			if want := []string{"agent-client ask 'two words' in ."}; strings.Join(commands, "|") != strings.Join(want, "|") {
				t.Errorf("the runner got %q, want %q", commands, want)
			}
			content, err := os.ReadFile(tracePath)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
			if len(lines) != 2 || hosttrace.TraceHeaderText(lines[0]+"\n") != hosttrace.TraceTextHeader {
				t.Fatalf("trace:\n%s", content)
			}
			fields := strings.Split(lines[1], "\t")
			if got, want := strings.Join(append(fields[:1:1], fields[4:]...), "\t"), "proc\t0\t5\tagent-client ask 'two words'\t.\tanswered\\n\t"; got != want {
				t.Errorf("trace line %q, want %q", got, want)
			}
		})
	}
}

// ProgramRun returns the compile error code and writes the errors to its
// writers, without ending the test process.
func TestFunctionalProgramRunCompileError(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "broken.cx")
	if err := os.WriteFile(program, []byte("package main\n\nfunc main() {\n\tvar x i32 = undefinedName\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := ProgramRun([]string{"--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &stdout, ProgramRunOptionsStderrWriter: &stderr})
	if code != valuetypes.CXCompilationError {
		t.Fatalf("ProgramRun returned %d, want %d", code, valuetypes.CXCompilationError)
	}
	if !strings.Contains(stdout.String()+stderr.String(), "undefinedName") {
		t.Errorf("the compile error is not in the writers, stdout %q, stderr %q", stdout.String(), stderr.String())
	}
}

// Two runs in one process, each with its own writers, so the flags of cx
// are parsed again.
func TestFunctionalProgramRunTwice(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "hello.cx")
	if err := os.WriteFile(program, []byte("package main\n\nfunc main() {\n\tprintf(\"hello\\n\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 2; run++ {
		var stdout bytes.Buffer
		if code := ProgramRun([]string{"--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &stdout}); code != 0 || stdout.String() != "hello\n" {
			t.Fatalf("run %d returned %d and printed %q", run, code, stdout.String())
		}
	}
}

// A run on the file system the host gives writes its files there, and the
// host can read them after the run, as it keeps the backing.
func TestFunctionalProgramRunHostFileSystem(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "write.cx")
	source := "package main\n\nimport \"sys/os\"\n\nfunc main() {\n\tvar f i32\n\tf = os.OpenReadWrite(\"host.tmp\")\n\tvar ok bool\n\tok = os.WriteUI32(f, 7U)\n\tok = os.Close(f)\n\tprintf(\"%v\\n\", ok)\n}\n"
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	fileSystem := sandbox.FileSystemMemoryMake()
	var stdout, stderr bytes.Buffer
	code := ProgramRun([]string{"--enable=file", program}, ProgramRunOptions{
		ProgramRunOptionsStdoutWriter: &stdout,
		ProgramRunOptionsStderrWriter: &stderr,
		ProgramRunOptionsFileSystem:   fileSystem,
	})
	if code != 0 || stdout.String() != "true\n" {
		t.Fatalf("ProgramRun returned %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	file, err := fileSystem.FileSystemFileOpen("host.tmp", os.O_RDONLY)
	if err != nil {
		t.Fatalf("the file is not in the host file system: %v", err)
	}
	content := make([]byte, 8)
	count, err := file.Read(content)
	if err != nil {
		t.Fatal(err)
	}
	if count != 4 || content[0] != 7 {
		t.Errorf("the file holds % x, want 07 00 00 00", content[:count])
	}
	if _, err := os.Stat(filepath.Join(dir, "host.tmp")); err == nil {
		t.Error("the run wrote the file to the OS sandbox")
	}
}
