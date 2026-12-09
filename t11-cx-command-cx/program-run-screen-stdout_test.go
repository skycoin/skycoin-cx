package cx

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const programRunScreenStdoutSource = `package main

import "sys/os"

func main() {
	var columns i32
	var rows i32
	columns, rows = os.TerminalSizeGet()
	printf("size %d %d\n", columns, rows)
	os.TerminalCursorMove(4, 2)
	printf("raw %v\n", os.TerminalRawSet(true))
	printf("key %d\n", os.TerminalKeyRead())
	printf("cooked %v\n", os.TerminalRawSet(false))
}
`

// programRunScreenStdoutChildEnv makes the test binary run the program
// through ProgramRun and print its output after the screen writes.
const programRunScreenStdoutChildEnv = "CX_TEST_SCREEN_STDOUT_CHILD"

// programRunScreenStdoutMarker separates what the screen wrote to the
// process standard output from what the program printed.
const programRunScreenStdoutMarker = "\n--- printed ---\n"

// An embedding host, such as the wasm playground, runs a program through
// ProgramRun without setting a screen. The terminal library then has no
// size, raw mode or keys, and the control sequences go to the standard
// output of the process. The run is a child process, so no earlier run in
// this process has set a screen.
func TestIntegrationProgramRunHostScreenStdout(t *testing.T) {
	if os.Getenv(programRunScreenStdoutChildEnv) == "1" {
		program := filepath.Join(t.TempDir(), "screen.cx")
		if err := os.WriteFile(program, []byte(programRunScreenStdoutSource), 0o644); err != nil {
			t.Fatal(err)
		}
		var printed bytes.Buffer
		code := ProgramRun([]string{program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &printed, ProgramRunOptionsStderrWriter: &printed})
		if _, err := os.Stdout.WriteString(programRunScreenStdoutMarker + printed.String()); err != nil {
			t.Fatal(err)
		}
		os.Exit(code)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestIntegrationProgramRunHostScreenStdout$")
	child.Env = append(os.Environ(), programRunScreenStdoutChildEnv+"=1")
	output, err := child.Output()
	if err != nil {
		t.Fatalf("child: %v\n%s", err, output)
	}
	written, printed, found := strings.Cut(string(output), programRunScreenStdoutMarker)
	if !found {
		t.Fatalf("no marker in %q", output)
	}
	if want := "\x1b[3;5H"; written != want {
		t.Errorf("the screen wrote %q to standard output, want %q", written, want)
	}
	if want := "size 0 0\nraw false\nkey -1\ncooked true\n"; printed != want {
		t.Errorf("the program printed %q, want %q", printed, want)
	}
}
