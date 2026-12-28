//go:build !nocxos

package cx

import (
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	core "github.com/skycoin/skycoin-cx/t5-cx-runtime-core"
)

const runFileWriteReadLoopSource = `package main

import "sys/os"

func main() {
	var file i32 = os.Create("allocs.txt")
	var i i32
	var ok bool
	var position i64
	var value ui32
	for i = 0; i < COUNT; i++ {
		position = os.Seek(file, 0L, 0)
		ok = os.WriteUI32(file, 7U)
		position = os.Seek(file, 0L, 0)
		value, ok = os.ReadUI32(file)
		ok = os.Sync(file)
		ok = os.Close(-1)
	}
	ok = os.Close(file)
}
`

// runFileLoopAllocs returns the allocations of one old loop run of source
// with COUNT replaced by count, on a memory file system, each run on its own
// compile as in runPrintAllocs.
func runFileLoopAllocs(t *testing.T, count int) float64 {
	t.Helper()
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		compileRunProgram(t, runBenchProgram{name: "file", source: strings.ReplaceAll(runFileWriteReadLoopSource, "COUNT", strconv.Itoa(count))})
		astbuild.AST.ProgramLibrariesEnabled[opcodetable.LibraryCodeFile] = true
		core.LibrariesEnabledResolve(astbuild.AST)
		astbuild.AST.ProgramFileSystem = sandbox.FileSystemMemoryMake()
		interpreter.RunPrepare(astbuild.AST)
		compiled = append(compiled, astbuild.AST)
	}
	next := 0
	return testing.AllocsPerRun(runs, func() {
		if err := interpreter.RunCompiled(compiled[next], 0, nil); err != nil {
			t.Fatal(err)
		}
		next++
	})
}

// TestFunctionalRunFileLoopAllocs writes, seeks, reads and syncs a file on the
// ram disk, and closes an unknown handle, once and a thousand times on the
// old loop. Both runs allocate the same, so the file commands allocate
// nothing, docs/Sandbox.md section 2.
func TestFunctionalRunFileLoopAllocs(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram()
	discardStdout(t)
	once := runFileLoopAllocs(t, 1)
	thousand := runFileLoopAllocs(t, 1000)
	if thousand != once {
		t.Errorf("%.0f allocations a run with 1000 loops, %.0f with 1", thousand, once)
	}
}
