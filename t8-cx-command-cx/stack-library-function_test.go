//go:build !nocxos

package cx

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The call stack a runtime error prints names a call of a system library
// function, osproc.Run here, by its live name.
func TestIntegrationStackNamesLibraryFunction(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program runs sh")
	}
	dir := t.TempDir()
	program := filepath.Join(dir, "stack.cx")
	source := `package main
import "sys/osproc"
func main() {
	runError, code, output := osproc.Run("sh -c 'exit 3'", 0, 0, ".")
	var zero i32
	var quotient i32 = code / zero
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "--enable=osproc", program)
	command.Dir = dir
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		t.Fatalf("cx did not fail: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "stack.cx:4 : osproc.Run() : 3") || !strings.Contains(string(output), "integer divide by zero") {
		t.Fatalf("output:\n%s", output)
	}
}
