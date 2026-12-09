package cx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFunctionalLexerTokensToFile runs cx -lexer on a source file, once to
// standard output and once with -lexer-output. Both print the same tokens
// with the file and line of each expression, and neither runs the program.
func TestFunctionalLexerTokensToFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "tokens.cx")
	if err := os.WriteFile(path, []byte("package main\n\nfunc main() {\n\ti32.print(7)\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	printed := executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, "", "-lexer", "tokens.cx")
	tokens := string(printed.stdout)
	for _, want := range []string{"#file: tokens.cx, line: 4\n", "#expression: i32.print(7)\n", "INTLIT 7\n", "RBRACE\n"} {
		if printed.exitCode != 0 || !strings.Contains(tokens, want) {
			t.Errorf("cx -lexer: exit code %d, tokens lack %q\n%s%s", printed.exitCode, want, tokens, printed.stderr)
		}
	}
	if strings.Contains(tokens, "\n7\n") {
		t.Errorf("cx -lexer ran the program\n%s", tokens)
	}
	if err := os.WriteFile(filepath.Join(directory, "other.cx"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	two := executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, "", "-lexer", "tokens.cx", "other.cx")
	if two.exitCode != 0 || string(two.stdout) != tokens || !strings.Contains(string(two.stderr), "Ignoring all except tokens.cx\n") {
		t.Errorf("cx -lexer with two files: exit code %d, stderr %q, want the tokens of tokens.cx alone", two.exitCode, two.stderr)
	}
	written := executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, "", "-lexer", "-lexer-output", "tokens.txt", "tokens.cx")
	file, err := os.ReadFile(filepath.Join(directory, "tokens.txt"))
	if written.exitCode != 0 || len(written.stdout) != 0 || err != nil || string(file) != tokens {
		t.Errorf("cx -lexer -lexer-output: exit code %d, printed %q, file %q (%v), want the tokens of cx -lexer", written.exitCode, written.stdout, file, err)
	}
}
