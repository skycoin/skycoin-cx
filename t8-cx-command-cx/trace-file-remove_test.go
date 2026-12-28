//go:build !nocxos

package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A traced run of a program that creates a new file, removes it and reads a
// missing file has a line for each, with a new file found false before and
// the tab, carriage return and backslash of the content escaped.
func TestIntegrationTraceNewFileRemoveAndMissingRead(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "trace.cx")
	source := `package main
import "sys/os"
import "sys/string"
func main() {
	var h i32 = os.Create("fresh.txt")
	var written bool = os.WriteUI8Slice(h, string.BytesOfString("a\tb\\c\r\n"))
	var closed bool = os.Close(h)
	var removed bool = os.Remove("fresh.txt")
	text, found := os.ReadAllText("missing.txt")
	printf("%v %v\n", removed, found)
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	tracePath := filepath.Join(dir, "trace.txt")
	cmd := exec.Command(os.Args[0], "--enable=file", "--sandbox", dir, "--trace", tracePath, program)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "true false\n" {
		t.Fatalf("cx: %v\n%s", err, out)
	}
	content, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	want := []string{
		"file\tFileOpen\t0\t0\t2\t0\tfresh.txt",
		"file\tFileWrite\t0\t0\t0\t7\tfresh.txt",
		"file\tFileClose\t0\t0\t0\t0\tfresh.txt\tfalse\t\ta\\tb\\\\c\\r\\n",
		"file\tFileRemove\t0\t-\t0\t0\tfresh.txt",
		"file\tFileRead\t1001\t-\t0\t0\tmissing.txt",
	}
	if len(lines) != len(want)+1 {
		t.Fatalf("trace:\n%s", content)
	}
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if got := strings.Join(append(fields[:1:1], fields[4:]...), "\t"); got != want[i] {
			t.Errorf("line %d is %q, want %q", i+1, got, want[i])
		}
	}
}
