package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runCompilerLibrarySource parses the two programs on standard input, each
// ended by a line ---, lowers the first after the second left its errors,
// and releases the image to make a new one in its slot (D152, D153).
const runCompilerLibrarySource = `package main

import "sys/compiler"
import "sys/cxir"
import "sys/os"

func sourceRead() (source [4096]ui8, size i32) {
	var line [256]ui8
	var length i32
	var i i32
	var done bool
	for !done {
		length = os.InputLineRead(line)
		if length < 0 {
			done = true
		} else {
			if length == 3 && line[0] == 45UB && line[1] == 45UB && line[2] == 45UB {
				done = true
			} else {
				for i = 0; i < length; i++ {
					source[size] = line[i]
					size++
				}
				source[size] = 10UB
				size++
			}
		}
	}
}

func main() {
	var name i64 = cxir.CxStringPoolTextAppend([7]ui8{109UB, 97UB, 105UB, 110UB, 46UB, 99UB, 120UB}, 7)
	var good [4096]ui8
	var goodSize i32
	var bad [4096]ui8
	var badSize i32
	good, goodSize = sourceRead()
	bad, badSize = sourceRead()
	var file i32 = compiler.CxCompilerSourceFileAppend(name, good, goodSize)
	var goodAst i64 = compiler.CxCompilerSourceParse()
	file = compiler.CxCompilerSourceFileAppend(name, bad, badSize)
	var badAst i64 = compiler.CxCompilerSourceParse()
	printf("bad parsed %v, errors %d\n", badAst > 0L, compiler.CxCompilerErrorCountGet())
	var image i64 = compiler.CxCompilerProgramLower(goodAst)
	printf("good lowered %v, errors %d\n", image > 0L, compiler.CxCompilerErrorCountGet())
	printf("release %d\n", cxir.CxProgramImageRelease(image))
	var again i64 = cxir.CxProgramImageCreate()
	printf("new handle %v, old handle reads %d, new handle reads %d\n", again > 0L && again != image, cxir.CxProgramImageFunctionCountGet(image), cxir.CxProgramImageFunctionCountGet(again))
}
`

// A lower clears the errors a parse before it left, and an image handle
// names no image once it is released, also after a new image takes its
// slot.
func TestFunctionalCompilerLibraryErrorsAndImageHandles(t *testing.T) {
	file := filepath.Join(t.TempDir(), "library.cx")
	if err := os.WriteFile(file, []byte(runCompilerLibrarySource), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "--enable=compiler,cxir", file)
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	cmd.Stdin = strings.NewReader("package main\nfunc main() {\n}\n---\npackage main\nfunc main() {\n\tvar x i32 = \"a\"\n\ti32.print(x)\n}\n---\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cx: %v\n%s", err, out)
	}
	want := "bad parsed true, errors 1\ngood lowered true, errors 0\nrelease 0\nnew handle true, old handle reads -1, new handle reads 0\n"
	if string(out) != want {
		t.Errorf("output %q, want %q", out, want)
	}
}

// runCompilerLibraryAstSource parses the program on standard input until
// every AST is in use, then releases one and parses again into its slot.
const runCompilerLibraryAstSource = `package main

import "sys/compiler"
import "sys/cxir"
import "sys/os"

func sourceRead() (source [4096]ui8, size i32) {
	var line [256]ui8
	var length i32
	var i i32
	length = os.InputLineRead(line)
	for length >= 0 {
		for i = 0; i < length; i++ {
			source[size] = line[i]
			size++
		}
		source[size] = 10UB
		size++
		length = os.InputLineRead(line)
	}
}

func main() {
	var name i64 = cxir.CxStringPoolTextAppend([7]ui8{109UB, 97UB, 105UB, 110UB, 46UB, 99UB, 120UB}, 7)
	var source [4096]ui8
	var size i32
	source, size = sourceRead()
	var file i32 = compiler.CxCompilerSourceFileAppend(name, source, size)
	var first i64 = compiler.CxCompilerSourceParse()
	printf("unused slot reads %d\n", compiler.CxCompilerProgramTypeCheck(first+1L))
	file = compiler.CxCompilerSourceFileAppend(name, source, size)
	var second i64 = compiler.CxCompilerSourceParse()
	file = compiler.CxCompilerSourceFileAppend(name, source, size)
	var third i64 = compiler.CxCompilerSourceParse()
	file = compiler.CxCompilerSourceFileAppend(name, source, size)
	var fourth i64 = compiler.CxCompilerSourceParse()
	printf("four parsed %v\n", first > 0L && second > 0L && third > 0L && fourth > 0L)
	file = compiler.CxCompilerSourceFileAppend(name, source, size)
	printf("fifth parse %d, errors %d\n", compiler.CxCompilerSourceParse(), compiler.CxCompilerErrorCountGet())
	printf("release %d, again %d\n", compiler.CxCompilerAstRelease(second), compiler.CxCompilerAstRelease(second))
	file = compiler.CxCompilerSourceFileAppend(name, source, size)
	var reused i64 = compiler.CxCompilerSourceParse()
	printf("new handle %v, old handle reads %d, new handle reads %d\n", reused > 0L && reused != second, compiler.CxCompilerProgramTypeCheck(second), compiler.CxCompilerProgramTypeCheck(reused))
}
`

// The compiler library refuses a parse when every AST is in use, and an
// AST handle names nothing once released or before its slot is parsed into,
// also after a new parse takes the slot (D152).
func TestFunctionalCompilerLibraryAstHandles(t *testing.T) {
	file := filepath.Join(t.TempDir(), "asts.cx")
	if err := os.WriteFile(file, []byte(runCompilerLibraryAstSource), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "--enable=compiler,cxir", file)
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	cmd.Stdin = strings.NewReader("package main\nfunc main() {\n}\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cx: %v\n%s", err, out)
	}
	want := "unused slot reads -1\nfour parsed true\nfifth parse -1, errors 1\nrelease 0, again -1\nnew handle true, old handle reads -1, new handle reads 0\n"
	if string(out) != want {
		t.Errorf("output %q, want %q", out, want)
	}
}
