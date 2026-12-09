package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// cx --repl compiles the lines typed at it together with the source files, so
// a line in main calls a function of a file. See #804.
func TestIntegrationReplSourceFilesPipedStdin(t *testing.T) {
	dir := t.TempDir()
	source := "package main\n\nfunc triple(x i32) (y i32) {\n\ty = x * 3\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "triple.cx"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "--repl", "triple.cx")
	command.Dir = dir
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	command.Stdin = strings.NewReader("var n i32 = 14\ni32.print(triple(n))\n")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("cx --repl triple.cx: %v\n%s", err, output)
	}
	const want = ":func main {...\n\t* :func main {...\n\t* 42\n:func main {...\n\t* * \nBye!\n"
	if !strings.HasSuffix(string(output), want) {
		t.Errorf("cx --repl triple.cx printed\n%s\nwant it to end with\n%s", output, want)
	}
}
