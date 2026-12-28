package embedding

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// programFuzzSources made the compiler panic, or come close to it.
var programFuzzSources = []string{
	"package main\n\nfunc f() {\n}\n\nfunc main() {\n\tvar x i32\n\tx = f()[0]\n}\n",
	"package main\n\nfunc main() {\n\ti32.print(i32.print[0])\n}\n",
	"package main\n\nimport \"sys/os\"\n\ntype Point struct {\n\tx i32\n}\n\nvar total i32 = 3\n\nfunc main() { global total\n\tvar points []Point\n\tpoints = append(points, Point{x: 1})\n\tfor i := 0; i < 3; i++ {\n\t\ttotal = total + points[0].x\n\t}\n\tprintf(\"%d\\n\", total)\n}\n",
}

// Source text that nobody checked gives compile errors and never a panic.
func FuzzProgramCompile(f *testing.F) {
	for _, source := range programFuzzSources {
		f.Add(source)
	}
	LibrariesPrepare()
	f.Fuzz(func(t *testing.T, source string) {
		prgrm := ProgramNew()
		prgrm.ProgramLibrariesEnabled = LibrariesDefault()
		if _, err := ProgramCompile(prgrm, []ast.CXSourceFilePathText{"main.cx"}, []string{source}); err != nil {
			t.Log(err)
		}
	})
}

// A function without a result has no value to index.
func TestFunctionalIndexOfNoValue(t *testing.T) {
	LibrariesPrepare()
	for _, source := range programFuzzSources[:2] {
		lines, code, _ := embeddingRun(t, []ast.CXSourceFilePathText{"main.cx"}, []string{source})
		if code == 0 || !strings.Contains(strings.Join(lines, "\n"), "index of an expression without a value") {
			t.Errorf("exit %d, errors %q", code, lines)
		}
	}
}

// A compile that ends inside a function leaves nothing for the next one, which
// checked the globals of the function before with names of its own.
func TestFunctionalCompileAfterUnfinishedFunction(t *testing.T) {
	LibrariesPrepare()
	broken := `package main
type T struct {
}
var gt *T
func churn(n i32) {
}
func main() { global gt
	for i = 0; i < 1; i++ {
		if !string.EqualityByByteValue(w[i%2][i/2], string.Concatenation/("w", i32.str(i))) {
		}
	}
}
`
	if lines, code, _ := embeddingRun(t, []ast.CXSourceFilePathText{"main.cx"}, []string{"package main\n\nfunc main() {\n}\n"}); code != 0 {
		t.Fatalf("exit %d, errors %q", code, lines)
	}
	if lines, code, _ := embeddingRun(t, []ast.CXSourceFilePathText{"broken.cx"}, []string{broken}); code == 0 {
		t.Fatalf("the broken program compiled, %q", lines)
	}
	if lines, code, _ := embeddingRun(t, []ast.CXSourceFilePathText{"empty.cx"}, []string{"package main\n"}); code != 0 {
		t.Errorf("exit %d, errors %q", code, lines)
	}
}
