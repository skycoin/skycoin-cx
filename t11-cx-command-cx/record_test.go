package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestRecordPrint runs cx record print on the golden record of
// t1-cx-runtime-hostrecord and on a copy with one changed byte.
func TestRecordPrint(t *testing.T) {
	golden := filepath.Join("..", "t1-cx-runtime-hostrecord", "testdata", "record-v1.cxrecord")
	want, err := os.ReadFile(filepath.Join("..", "t1-cx-runtime-hostrecord", "testdata", "record-v1.txt"))
	if err != nil {
		t.Fatal(err)
	}
	code, stdout := recordPrintTestRun(t, golden)
	if code != 0 || !bytes.Equal(stdout, want) {
		t.Errorf("cx record print exits %d and prints\n%s\nwant\n%s", code, stdout, want)
	}
	content, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	content[len(content)/2] ^= 1
	changed := filepath.Join(t.TempDir(), "changed.cxrecord")
	if err := os.WriteFile(changed, content, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, stdout := recordPrintTestRun(t, changed); code != 1 || len(stdout) != 0 {
		t.Errorf("a changed record exits %d and prints %q", code, stdout)
	}
}

// recordPrintTestRun runs cx record print on path and returns its exit code
// and standard output.
func recordPrintTestRun(t *testing.T, path string) (int, []byte) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "record", "print", path)
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	stdout, err := cmd.Output()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), stdout
}
