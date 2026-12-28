package cx

import (
	"fmt"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

const runCxConstantsSource = `package main

import "sys/cx"

func main() {
	printf("%d %d %d %d %d %d\n", cx.SUCCESS, cx.COMPILATION_ERROR, cx.PANIC, cx.INTERNAL_ERROR, cx.ASSERT, cx.RUNTIME_ERROR)
	printf("%d %d %d %d %d\n", cx.RUNTIME_STACK_OVERFLOW_ERROR, cx.RUNTIME_HEAP_EXHAUSTED_ERROR, cx.RUNTIME_INVALID_ARGUMENT, cx.RUNTIME_SLICE_INDEX_OUT_OF_RANGE, cx.RUNTIME_NOT_IMPLEMENTED)
	printf("%d\n", cx.POINTER_SIZE)
}
`

// Each cx.* constant a program reads is the exit code or size of its name.
func TestFunctionalCxConstants(t *testing.T) {
	printed, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, runCxConstantsSource)
	want := fmt.Sprintf("%d %d %d %d %d %d\n%d %d %d %d %d\n%d\n",
		valuetypes.CXSuccess, valuetypes.CXCompilationError, valuetypes.CXPanic, valuetypes.CXInternalError, valuetypes.CXAssert, valuetypes.CXRuntimeError,
		valuetypes.CXRuntimeStackOverflowError, valuetypes.CXRuntimeHeapExhaustedError, valuetypes.CXRuntimeInvalidArgument, valuetypes.CXRuntimeSliceIndexOutOfRange, valuetypes.CXRuntimeNotImplemented,
		valuetypes.PointerSizeBytes)
	if problems != nil || printed != want {
		t.Errorf("printed %q, errors %q, want %q", printed, problems, want)
	}
}
