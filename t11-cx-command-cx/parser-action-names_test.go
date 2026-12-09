package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// The value of a global without a type depends only on the globals it names,
// so neither the key x of a struct literal nor the field x after p. makes x
// and p a cycle.
func TestFunctionalGlobalInferredFieldNames(t *testing.T) {
	const source = `package main
type P struct {
	x i32
}
var p = P{x: 4}
var x = p.x
func main() {
	global x
	i32.print(x)
}
`
	printed, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, source)
	if problems != nil || printed != "4\n" {
		t.Errorf("printed %q, errors %q, want 4", printed, problems)
	}
}

// a, b := f() declares a local for a name an import into scope brings in, as
// a single := does, so the global keeps its value.
func TestFunctionalParserActionMultipleAssignmentImportScoped(t *testing.T) {
	const source = `package geometry
var Count i32 = 7

package main
import (Count) "geometry"
func pair() (a i32, b i32) {
	a = 1
	b = 2
}
func shown() {
	global Count
	i32.print(Count)
}
//cx:masking warning
func main() {
	Count, other := pair()
	printf("%d %d\n", Count, other)
	shown()
}
`
	printed, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, source)
	if printed != "1 2\n7\n" {
		t.Errorf("printed %q, errors %q, want 1 2 and 7", printed, problems)
	}
}
