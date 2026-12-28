package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const runOsprocCommandSplitChildSource = `package main

import "sys/os"

func main() { global os.Args
	for i := 0; i < len(os.Args); i++ {
		printf("[%s]", os.Args[i])
	}
	printf("\n")
}
`

// runOsprocCommandSplitParentSource runs COMMAND, a raw string, so the
// backslashes of a Windows path reach osproc as they are.
const runOsprocCommandSplitParentSource = "package main\n\nimport \"sys/osproc\"\n\nfunc main() {\n" +
	"\tvar runError i32\n\tvar exitCode i32\n\tvar stdout str\n\tvar stderr str\n" +
	"\trunError, exitCode, stdout, stderr = osproc.RunOutputSplit(`COMMAND`, 0, 0, \".\")\n" +
	"\tprintf(\"%d %d %s\", runError, exitCode, stdout)\n}\n"

// osproc.RunOutputSplit splits its command on runs of spaces and tabs, keeps
// a quoted word whole, joins quoted and plain parts of one word and keeps
// the backslashes of a quoted path (#118).
func TestFunctionalOsprocCommandSplit(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "child.cx")
	parent := filepath.Join(dir, "parent.cx")
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	command := "'" + executable + "'  \"" + child + "\" ++'a b'\t++c'd e'f   ++\"g\"h"
	if err := os.WriteFile(child, []byte(runOsprocCommandSplitChildSource), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(parent, []byte(strings.Replace(runOsprocCommandSplitParentSource, "COMMAND", command, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "--enable=osproc", parent)
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cx: %v\n%s", err, out)
	}
	if want := "0 0 [++a b][++cd ef][++gh]\n"; string(out) != want {
		t.Errorf("output %q, want %q", out, want)
	}
}
