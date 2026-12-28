package embedding

import (
	"os"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

// embeddingRun compiles sources into a new program and runs it on the old
// loop, returning the compile errors, the exit code and what it printed.
func embeddingRun(t *testing.T, fileNames []ast.CXSourceFilePathText, sources []string) ([]string, int32, string) {
	t.Helper()
	prgrm := ProgramNew()
	prgrm.ProgramLibrariesEnabled = LibrariesDefault()
	errorLines, err := ProgramCompile(prgrm, fileNames, sources)
	if err != nil {
		return errorLines, valuetypes.CXCompilationError, ""
	}
	code, printed := embeddingOldLoopRun(t, prgrm)
	return errorLines, code, printed
}

// embeddingOldLoopRun runs prgrm on the old loop with its stdout in a file,
// as js/wasm has no pipe, and returns the exit code and what it printed.
func embeddingOldLoopRun(t *testing.T, prgrm *ast.CXProgram) (int32, string) {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	}()
	stdout := os.Stdout
	os.Stdout = file
	code := programrun.ExecutorRun(prgrm, programrun.ExecutorOld, nil)
	os.Stdout = stdout
	printed, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return code, string(printed)
}

func TestFunctionalProgramCompileRepeated(t *testing.T) {
	LibrariesPrepare()
	square := `package main

func square(n i32) (out i32) {
	out = n * n
}

func main() {
	var values [3]i32
	var i i32
	for i = 0; i < 3; i++ {
		values[i + 0] = square(i + 2)
	}
	i32.print(values[2])
}
`
	helper := `package main

type Pair struct {
	left i32
	right i32
}
`
	pair := `package main

func main() {
	var p Pair
	p.left = 20
	p.right = 22
	i32.print(p.left + p.right)
}
`
	broken := `package main

func main() {
	var x i32
	x = "text"
}
`
	for round := 0; round < 3; round++ {
		if errorLines, code, printed := embeddingRun(t, []ast.CXSourceFilePathText{"square.cx"}, []string{square}); code != 0 || printed != "16\n" {
			t.Fatalf("round %d square: code %d, printed %q, errors %q", round, code, printed, errorLines)
		}
		if errorLines, code, printed := embeddingRun(t, []ast.CXSourceFilePathText{"pair.cx", "helper.cx", "other.cx"}, []string{pair, helper, "package main\n"}); code != 0 || printed != "42\n" {
			t.Fatalf("round %d pair: code %d, printed %q, errors %q", round, code, printed, errorLines)
		}
		errorLines, code, _ := embeddingRun(t, []ast.CXSourceFilePathText{"broken.cx"}, []string{broken})
		if code != valuetypes.CXCompilationError || len(errorLines) == 0 || !strings.HasPrefix(errorLines[0], "error: broken.cx:5") {
			t.Fatalf("round %d broken: code %d, errors %q", round, code, errorLines)
		}
	}
}

func TestFunctionalCompilerStateReset(t *testing.T) {
	LibrariesPrepare()
	if _, err := ProgramCompile(ProgramNew(), []ast.CXSourceFilePathText{"a.cx", "b.cx", "c.cx"}, []string{"package main\n", "package main\n", "package main\nfunc main() {}\n"}); err != nil {
		t.Fatal(err)
	}
	prgrm := ProgramNew()
	CompilerStateReset(prgrm)
	if astbuild.CurrentFile != ast.SourceFileGidNil {
		t.Fatalf("the current file %v of the compile before is kept", astbuild.CurrentFile)
	}
}

// A program of the host compiles another program with sys/compiler, which
// LibrariesPrepare installed, and runs its image.
func TestFunctionalProgramCompileCompilerLibrary(t *testing.T) {
	LibrariesPrepare()
	source, err := os.ReadFile("../tests/functional/test-compiler-compile.cx")
	if err != nil {
		t.Fatal(err)
	}
	for round := 0; round < 2; round++ {
		prgrm := ProgramNew()
		prgrm.ProgramLibrariesEnabled = LibrariesDefault()
		for _, name := range []syspackages.PackageLibraryName{"compiler", "cxir"} {
			library, found := opcodetable.LibraryByName(name)
			if !found {
				t.Fatalf("no library %s", name)
			}
			prgrm.ProgramLibrariesEnabled[library.LibraryCode] = true
		}
		if errorLines, err := ProgramCompile(prgrm, []ast.CXSourceFilePathText{"test-compiler-compile.cx"}, []string{string(source)}); err != nil {
			t.Fatalf("round %d: %v %q", round, err, errorLines)
		}
		prgrm.ProgramStdinInit(strings.NewReader("package main\n\nfunc main() {\n\ti32.print(6 * 7)\n}\n"))
		code, printed := embeddingOldLoopRun(t, prgrm)
		if code != 0 || !strings.HasPrefix(printed, "file 0, image true, errors 0\n") || !strings.HasSuffix(printed, "42\nrun 0\n") {
			t.Fatalf("round %d: code %d, printed %q", round, code, printed)
		}
	}
}
