package cx

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// TestFunctionalCompileTargetSourcesClosed refuses an import of a package
// whose files the host did not give when CompileTargetSourcesClosed is set,
// where a compile without it looks for the package under CXPATH.
func TestFunctionalCompileTargetSourcesClosed(t *testing.T) {
	const source = "package main\nimport \"ledger\"\nfunc main() {\n\ti32.print(1)\n}\n"
	const refusal = "the program is the files it was given, so every package it imports must be one of them"
	problems := compileTimeIfCompile(t, ast.CompileTarget{CompileTargetSourcesClosed: true}, source)
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), refusal) {
		t.Errorf("closed sources: %q, want %q", problems, refusal)
	}
	problems = compileTimeIfCompile(t, ast.CompileTarget{}, source)
	if strings.Contains(strings.Join(problems, "\n"), refusal) {
		t.Errorf("open sources: %q", problems)
	}
}
