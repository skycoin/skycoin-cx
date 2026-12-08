package cx

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// runPreliminaryStringsPairUse declares p of type Pair and prints a field,
// so it fails when the first pass of the compiler did not find Pair in main.
const runPreliminaryStringsPairUse = "type Pair struct {\n\tleft i32\n}\n\nvar p Pair\n\nfunc main() { global p\n\tp.left = 3\n\ti32.print(p.left)\n}\n"

// The first pass of the compiler finds packages and types line by line. A
// package clause or a backtick inside a string literal or a comment does not
// move what follows to another package or hide it (#675).
func TestFunctionalPreliminaryStringsIgnored(t *testing.T) {
	cases := []struct {
		name   string
		before string
	}{
		{"line comment", "// a ` b\n"},
		{"block comment", "/* a ` b */\n"},
		{"escaped quote", "var s str = \"x\\\" package other \"\n\nfunc sUse() { global s\n\tprintf(\"%s\", s)\n}\n"},
		{"raw string", "var r str = `x\npackage other\ny`\n\nfunc rUse() { global r\n\tprintf(\"%s\", r)\n}\n"},
	}
	for _, c := range cases {
		source := "package main\n\n" + c.before + "\n" + runPreliminaryStringsPairUse
		if printed, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, source); problems != nil || printed != "3\n" {
			t.Errorf("%s: printed %q, errors %q, want 3", c.name, printed, problems)
		}
	}

	// A string that a newline ends hides nothing after it, so the one error
	// is the string.
	source := "package main\n\nvar s str = \"open\npackage other\n" + runPreliminaryStringsPairUse
	if _, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, source); len(problems) != 1 || !strings.Contains(problems[0], "main.cx:3:13 newline in string") {
		t.Errorf("unclosed string: errors %q, want one at main.cx:3:13", problems)
	}
}
