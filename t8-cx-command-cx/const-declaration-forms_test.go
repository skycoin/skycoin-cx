package cx

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// runConstDeclarationSource holds the const forms the grammar reads only
// after they are written out: a hex literal of a float const, a value
// continued on the next line, specs split by semicolons, and iota and
// comments that name iota (skycoin-cx#683).
const runConstDeclarationSource = `package main

const Big f64 = 0x10
const Sum i64 = 1 +
	2
const (Semi = iota; Colon)
const (
	Counted = iota // iota 5
	Next /* iota */
)
const Quoted = "iota 5"
const Pair, Other = iota, iota + 1

func main() {
	f64.print(Big)
	i64.print(Sum)
	i32.print(Colon)
	i32.print(Next)
	printf("%s\n", Quoted)
	i32.print(Other)
}
`

// The const forms of runConstDeclarationSource take their values, and a
// spec of names alone repeats the type of the spec before it, so it is
// refused with it.
func TestFunctionalConstDeclarationForms(t *testing.T) {
	printed, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, runConstDeclarationSource)
	if want := "16\n3\n1\n1\niota 5\n1\n"; problems != nil || printed != want {
		t.Errorf("printed %q, errors %q, want %q", printed, problems, want)
	}

	source := "package main\nconst N = 5\nconst (\n\tP i64 = N\n\tQ\n)\nfunc main() {\n}\n"
	_, problems = sourceCompileRunOutput(t, ast.CompileTarget{}, source)
	if len(problems) != 2 || !strings.Contains(problems[0], "main.cx:4:") || !strings.Contains(problems[1], "main.cx:5:") || !strings.Contains(problems[1], "'Q' of type 'i64'") {
		t.Errorf("errors %q, want P at line 4 and Q of type i64 at line 5", problems)
	}
}
