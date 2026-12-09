package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// opcodegenRunMainEnvironment makes the test binary run main, so a test
// runs the command as make generate-opcodes does.
const opcodegenRunMainEnvironment = "CX_OPCODEGEN_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(opcodegenRunMainEnvironment) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// opcodegenRun runs the command with arguments and returns its exit code
// and standard error.
func opcodegenRun(t *testing.T, arguments ...string) (int, string) {
	t.Helper()
	command := exec.Command(os.Args[0], arguments...)
	command.Env = append(os.Environ(), opcodegenRunMainEnvironment+"=1")
	var errorOutput bytes.Buffer
	command.Stderr = &errorOutput
	err := command.Run()
	var exitError *exec.ExitError
	if err != nil && !errors.As(err, &exitError) {
		t.Fatal(err)
	}
	return command.ProcessState.ExitCode(), errorOutput.String()
}

// -root is a host path, and every generated file is checked below it, so
// the files of this checkout are up to date and a root with no files is not.
func TestIntegrationOpcodeTableRoot(t *testing.T) {
	if code, errorOutput := opcodegenRun(t, "-root", "..", "-check"); code != 0 {
		t.Errorf("opcodegen -root .. -check gave exit %d\n%s", code, errorOutput)
	}
	emptyRoot := t.TempDir()
	if code, errorOutput := opcodegenRun(t, "-root", emptyRoot, "-check"); code != 1 || !strings.Contains(errorOutput, filepath.ToSlash(filepath.Join("t1-cx-core-opcodetable", "opcode-signatures_gen.go"))+" is out of date") {
		t.Errorf("opcodegen -check of an empty root gave exit %d\n%s", code, errorOutput)
	}
	for _, refusal := range []struct {
		rootText string
		want     string
	}{
		{"caf\u00e9", "opcodegen: -root: path \"caf\u00e9\" holds byte 0xc3 at offset 3"},
		// A relative root is checked whole, and its files are over 255 bytes.
		{strings.Repeat("r", 240), "longer than 255"},
	} {
		if code, errorOutput := opcodegenRun(t, "-root", refusal.rootText, "-check"); code != 1 || !strings.Contains(errorOutput, refusal.want) {
			t.Errorf("opcodegen -root %s gave exit %d\n%s\nwant %q", refusal.rootText, code, errorOutput, refusal.want)
		}
	}
}
