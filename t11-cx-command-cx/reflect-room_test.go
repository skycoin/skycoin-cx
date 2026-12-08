package cx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The types of a compiled source that do not fit the room of the running
// program's type table are refused, so the compiler library gives no struct
// handle, while a small source gets a struct whose pointer field points back
// to it. The program has types of its own, so the appended types land past
// the first index.
func TestIntegrationReflectCompiledTypesWithoutRoom(t *testing.T) {
	program := filepath.Join(t.TempDir(), "room.cx")
	source := `package main
import "sys/compiler"
import "sys/cxir"
import "sys/os"
import "sys/reflect"
type Own struct {
	a i32
	b *Own
}
func main() {
	var own Own
	var ownType i64 = reflect.CxTypeOfValueGet(own)
	var source [32768]ui8
	var size i32
	var line [256]ui8
	var i i32
	var length i32 = os.InputLineRead(line)
	for length >= 0 {
		for i = 0; i < length; i++ {
			source[size] = line[i]
			size++
		}
		source[size] = 10UB
		size++
		length = os.InputLineRead(line)
	}
	var file i32 = compiler.CxCompilerSourceFileAppend(cxir.CxStringPoolTextAppend([6]ui8{97UB, 115UB, 116UB, 46UB, 99UB, 120UB}, 6), source, size)
	var ast i64 = compiler.CxCompilerSourceParse()
	var checked i32 = compiler.CxCompilerProgramTypeCheck(ast)
	var first i64 = compiler.CxAstPackageStructGet(ast, 0, 0)
	printf("structs %d, handle %v, points back %v\n", compiler.CxAstPackageStructCountGet(ast, 0), first != 0L, reflect.CxPointerElementTypeGet(reflect.CxStructFieldTypeGet(first, 0)) == first && first != 0L)
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var large strings.Builder
	large.WriteString("package main\n")
	for i := range 300 {
		fmt.Fprintf(&large, "type S%d struct {\n\tx i32\n}\n", i)
	}
	large.WriteString("func main() {\n}\n")
	for _, run := range []struct{ input, want string }{
		{large.String(), "structs 300, handle false, points back false\n"},
		{"package main\ntype P struct {\n\tnext *P\n}\nfunc main() {\n}\n", "structs 1, handle true, points back true\n"},
	} {
		command := exec.Command(os.Args[0], "--enable=compiler,cxir,reflect", program)
		command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
		command.Stdin = strings.NewReader(run.input)
		output, err := command.CombinedOutput()
		if err != nil || string(output) != run.want {
			t.Errorf("cx: %v\n%s\nwant %s", err, output, run.want)
		}
	}
}
