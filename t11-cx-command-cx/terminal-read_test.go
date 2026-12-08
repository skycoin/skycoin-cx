package cx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const terminalReadSource = `package main

import "sys/os"

func main() {
	var buffer [3]ui8
	var line [8]ui8
	var index i32
	var length i32
	var character i32
	printf("args %d\n", os.ArgCount())
	for index = -1; index <= os.ArgCount(); index++ {
		length = os.ArgRead(index, buffer)
		printf("arg %d length %d", index, length)
		if length > 0 {
			for character = 0; character < length; character++ {
				printf(" %d", ui8.i32(buffer[character]))
			}
		}
		printf("\n")
	}
	length = os.InputLineRead(line)
	for length >= 0 {
		printf("line length %d", length)
		if length > 0 {
			for character = 0; character < length; character++ {
				printf(" %d", ui8.i32(line[character]))
			}
		}
		printf("\n")
		length = os.InputLineRead(line)
	}
	printf("end %d\n", length)
}
`

// TestFunctionalTerminalArgumentsAndLines runs a program that reads its
// arguments, past both ends, into a short buffer, and reads lines of
// standard input: a CR LF line, an empty line, a line longer than the 4096
// byte read buffer and a last line without a newline.
func TestFunctionalTerminalArgumentsAndLines(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "read.cx")
	if err := os.WriteFile(path, []byte(terminalReadSource), 0o600); err != nil {
		t.Fatal(err)
	}
	stdin := "one\r\n\n" + strings.Repeat("x", 5000) + "\nlast"
	want := "args 2\narg -1 length -1\narg 0 length 3 49 48 48\narg 1 length 1 48\narg 2 length -1\n" +
		"line length 3 111 110 101\nline length 0\nline length 8 120 120 120 120 120 120 120 120\nline length 4 108 97 115 116\nend -1\n"
	for _, executor := range []string{"--executor=old", "--executor=vm"} {
		run := executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, stdin, executor, path, "++1000", "++0")
		if run.exitCode != 0 || string(run.stdout) != want {
			t.Errorf("%s: exit code %d, printed\n%s\nwant\n%s\n%s", executor, run.exitCode, run.stdout, want, run.stderr)
		}
	}
}
