package cx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
)

// gcBenchPrograms are the GC tests BenchmarkRunGC runs as cxtest does, with
// -heap-initial 0, so nearly every allocation collects.
var gcBenchPrograms = []string{
	"test-escape-gc.cx",
	"test-gc-array-pointer.cx",
	"test-gc-array-field.cx",
	"test-gc-slice-struct.cx",
	"test-gc-nested.cx",
}

// BenchmarkRunGC times execute.RunCompiled on gcBenchPrograms with an
// initial heap of 0 bytes. The compile and RunPrepare, which allocates the
// heap and the collector scratch for the heap cap, are not timed.
func BenchmarkRunGC(b *testing.B) {
	initProgram()
	initHeap := opcodetable.HeapSizeInit
	opcodetable.HeapSizeInit = 0
	defer func() { opcodetable.HeapSizeInit = initHeap }()
	for _, programPath := range gcBenchPrograms {
		source, err := os.ReadFile(filepath.Join("..", "tests", programPath))
		if err != nil {
			b.Fatal(err)
		}
		p := runBenchProgram{name: programPath, source: string(source)}
		b.Run(programPath, func(b *testing.B) {
			discardStdout(b)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				ast.ProgramMemoryRelease(astbuild.AST)
				compileRunProgram(b, p)
				interpreter.RunPrepare(astbuild.AST)
				b.StartTimer()
				if err := interpreter.RunCompiled(astbuild.AST, 0, nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
