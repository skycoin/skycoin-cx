package cx

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
)

// The -ast output gives each statement the whole text of its source line,
// which the lexer collects as it reads the line.
func TestFunctionalLexerLineText(t *testing.T) {
	const source = "package main\nfunc main() {\n\tvar a i32 = 40\n\ti32.print(a + 2)\n}\n"
	if problems := compileTimeIfCompile(t, ast.CompileTarget{}, source); problems != nil {
		t.Fatal(problems)
	}
	tree := string(ast.ToString(astbuild.AST))
	for _, want := range []string{"Line: 3: var a i32 = 40\n", "Line: 4: i32.print(a + 2)\n"} {
		if !strings.Contains(tree, want) {
			t.Errorf("the AST holds no %q:\n%s", want, tree)
		}
	}
}
