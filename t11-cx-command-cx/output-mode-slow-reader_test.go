package cx

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A reader that takes the output late fills the pipe, so the writing
// thread of the thread mode blocks and the ring fills. The program then
// waits for space, and every line still arrives once and in order.
func TestIntegrationOutputModeThreadSlowReader(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "lines.cx")
	if err := os.WriteFile(path, []byte(outputModeSource), 0o600); err != nil {
		t.Fatal(err)
	}
	var lines strings.Builder
	for index := range outputModeLineCount {
		fmt.Fprintf(&lines, "line %d\n", index)
	}
	command := exec.Command(os.Args[0], "--executor=vm", "--output-mode=thread", path)
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	command.Dir = directory
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	printed, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Wait(); err == nil {
		t.Error("the failed test of the program did not fail the run")
	}
	head, _, found := strings.Cut(string(printed), "after the lines")
	if lastLine := strings.LastIndex(head, "\n"); !found || head[:lastLine+1] != lines.String() {
		t.Errorf("%d bytes before the failed test, want %d", len(head), lines.Len())
	}
}
