package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A program of more than 65536 arguments and type signatures runs, so an
// object Gid keeps every bit of its index (docs/ObjectModel.md).
func TestIntegrationObjectModelLargeProgram(t *testing.T) {
	var source strings.Builder
	source.WriteString("package main\nfunc main() {\n\tvar x i32\n")
	for range 20000 {
		source.WriteString("\tx = x + 1\n")
	}
	source.WriteString("\tprintf(\"%d\\n\", x)\n}\n")
	program := filepath.Join(t.TempDir(), "large.cx")
	if err := os.WriteFile(program, []byte(source.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], program)
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.Output()
	if err != nil || string(output) != "20000\n" {
		t.Fatalf("cx: %v\n%s", err, output)
	}
}
