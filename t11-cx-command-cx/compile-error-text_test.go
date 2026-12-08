package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// Compile errors that no program of tests/ makes print their own text at
// the place of the mistake, with no column where the column is not known.
func TestFunctionalCompileErrorText(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"struct field twice", "package main\ntype P struct {\n\ta i32\n\ta i32\n}\nfunc main() {\n}\n", "error: main.cx:4:2 Multiply defined struct field: a"},
		{"index type", "package main\nfunc main() {\n\tvar a [3]i32\n\tvar f f32 = 1.0\n\ti32.print(a[f])\n}\n", "error: main.cx:5:14 wrong index type; expected either 'i32' or 'i64', got 'f32'"},
		{"no column", "package main\nfunc main() {\n\tvar b bool\n\tvar c bool\n\tvar x i32\n\tx = b & c\n\ti32.print(x)\n}\n", "error: main.cx:6 invalid argument types for 'bitand' operator"},
		{"aff clause", "package main\nfunc main() {\n\tvar a aff = #{bad(x)}\n\ti32.print(len(serialize(a)))\n}\n", "error: main.cx:3:16 invalid aff literal: unknown clause 'bad', expected mem, pkg, fn, var or strct"},
	}
	for _, c := range cases {
		if _, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, c.source); len(problems) == 0 || problems[0] != c.want {
			t.Errorf("%s: errors %q, want %q", c.name, problems, c.want)
		}
	}
}
