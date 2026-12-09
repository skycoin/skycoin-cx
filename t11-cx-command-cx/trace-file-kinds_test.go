//go:build !nocxos

package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const traceFileKindsSource = `package main

import "sys/os"
import "sys/string"

func main() {
	var file i32 = os.Create("out.txt")
	var done bool = os.WriteUI8Slice(file, string.BytesOfString("text\n"))
	var position i64 = os.Seek(file, 0L, 0)
	done = os.Sync(file)
	done = os.Close(file)
	text, found := os.ReadAllText("out.txt")
	done = os.Remove("out.txt")
	done = os.DirectoryCreate("tree/leaf")
	names, listed := os.DirectoryList("tree")
	done = os.DirectoryRemove("tree")
	var directory str = os.GetWorkingDirectory()
}
`

// A traced run names each file command by its kind, one line per command
// in the order the program runs them, for every file kind of
// docs/Sandbox.md section 2.
func TestIntegrationTraceNamesEveryFileKind(t *testing.T) {
	directory := t.TempDir()
	program := filepath.Join(directory, "kinds.cx")
	if err := os.WriteFile(program, []byte(traceFileKindsSource), 0o644); err != nil {
		t.Fatal(err)
	}
	tracePath := filepath.Join(directory, "trace.txt")
	command := exec.Command(os.Args[0], "--enable=file", "--sandbox", directory, "--trace", tracePath, program)
	command.Dir = directory
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("cx: %v\n%s", err, output)
	}
	content, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, line := range strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")[1:] {
		if fields := strings.Split(line, "\t"); len(fields) > 4 && fields[0] == "file" {
			kinds = append(kinds, fields[4])
		}
	}
	want := "FileOpen FileWrite FileSeek FileSync FileClose FileRead FileRemove DirectoryTreeCreate DirectoryEntriesRead DirectoryTreeRemove WorkingDirectoryRead"
	if got := strings.Join(kinds, " "); got != want {
		t.Errorf("trace kinds\n%s\nwant\n%s\ntrace:\n%s", got, want, content)
	}
}
