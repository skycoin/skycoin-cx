package cx

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// runInvariantTestSource counts to limit and then reads an object its state
// does not have when broken is 1, which fails an assert of its run.
func runInvariantTestSource(limit int, broken int) string {
	return fmt.Sprintf(`package main

import "sys/toyassert"

func main() {
	var count i32
	for count < %d {
		count = count + 1
	}
	toyassert.ObjectRead(%d)
	printf("%%d\n", count)
}
`, limit, broken)
}

var runInvariantTestLibraryRegister = sync.OnceValue(func() error {
	return extension.LibraryRegister(extension.Library{
		LibraryName:               "toyassert",
		LibraryProgramsConcurrent: true,
		LibraryFunctions: []extension.Function{
			{FunctionName: "toyassert.ObjectRead", FunctionInputs: "i32", FunctionRun: func(prgrm *ast.CXProgram, inputs []ast.CXValue, _ []ast.CXValue) {
				if inputs[0].I32Get(prgrm) == 1 {
					prgrm.CxIrState.CXFunctionMng.CXFunctionGet(ast.CXFunctionGidNil)
				}
			}},
		},
	})
})

// A failed assert of a run ends that run with an error that names the assert,
// and the runs beside it print their whole output, on both loops.
func TestFunctionalRunInvariantEndsOneOfManyRuns(t *testing.T) {
	if err := runInvariantTestLibraryRegister(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var runs sync.WaitGroup
	for index := range 24 {
		executor, broken, limit := []string{"old", "vm"}[index%2], index%3/2, 20000+index
		program := programRunTestProgramWrite(t, dir, fmt.Sprintf("run%d.cx", index), runInvariantTestSource(limit, broken))
		runs.Go(func() {
			var stdout, stderr bytes.Buffer
			code := ProgramRun([]string{"--enable=toyassert", "--executor=" + executor, "--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &stdout, ProgramRunOptionsStderrWriter: &stderr})
			if broken == 1 {
				if code != assert.ExitCode || stdout.Len() != 0 || !strings.Contains(stderr.String(), "run invariant violated at ") || !strings.Contains(stderr.String(), "CXFunction Gid 0x0 is nil or negative") {
					t.Errorf("run %d on %s returned %d, stdout %q, stderr %q", index, executor, code, stdout.String(), stderr.String())
				}
				return
			}
			if code != valuetypes.CXSuccess || stdout.String() != fmt.Sprintf("%d\n", limit) || stderr.Len() != 0 {
				t.Errorf("run %d on %s returned %d, stdout %q, stderr %q", index, executor, code, stdout.String(), stderr.String())
			}
		})
	}
	runs.Wait()
}

// A command such as cx build ends with the exit code of a failed assert.
func TestFunctionalRunInvariantCommandCode(t *testing.T) {
	code := commandCodeOf(func(*cobra.Command, []string) int {
		assert.RunInvariantTrue(&assert.RunInvariantState{}, false, "the compile is broken")
		return 0
	}, nil, nil)
	if code != assert.ExitCode {
		t.Errorf("the exit code is %d, want %d", code, assert.ExitCode)
	}
}
