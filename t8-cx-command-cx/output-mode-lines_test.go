package cx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// outputModeLineCount is the number of lines the program prints, about 200
// KiB, more than the 64 KiB ring of the thread mode holds.
const outputModeLineCount = 20000

const outputModeSource = `package main

func main() {
	var i i32
	for i = 0; i < 20000; i++ {
		printf("line %d\n", i)
	}
	test(1, 2, "after the lines")
	printf("!")
}
`

// TestFunctionalOutputModeKeepsEveryLine runs a program on vm in each
// --output-mode. Every mode prints every line in order, more than the ring of
// the thread mode holds, and the failed test prints after all of them. A
// one byte print after the failed test is not lost, and an unknown mode is
// refused.
func TestFunctionalOutputModeKeepsEveryLine(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "lines.cx")
	if err := os.WriteFile(path, []byte(outputModeSource), 0o600); err != nil {
		t.Fatal(err)
	}
	var lines strings.Builder
	for index := range outputModeLineCount {
		fmt.Fprintf(&lines, "line %d\n", index)
	}
	for _, mode := range []string{"batch", "instant", "thread"} {
		run := executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, "", "--executor=vm", "--output-mode="+mode, path)
		printed := string(run.stdout)
		head, tail, found := strings.Cut(printed, "after the lines")
		lastLine := strings.LastIndex(head, "\n")
		if !found || head[:lastLine+1] != lines.String() || !strings.HasSuffix(tail, "\n!") {
			t.Errorf("--output-mode=%s: exit code %d, %d bytes before the failed test, want %d, after it %q\n%s", mode, run.exitCode, len(head), lines.Len(), tail, run.stderr)
		}
	}
	run := executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, "", "--executor=vm", "--output-mode=fast", path)
	if run.exitCode == 0 || len(run.stdout) != 0 || !strings.Contains(string(run.stderr), `unknown --output-mode "fast"`) {
		t.Errorf("--output-mode=fast: exit code %d, printed %d bytes, stderr %s", run.exitCode, len(run.stdout), run.stderr)
	}
}
