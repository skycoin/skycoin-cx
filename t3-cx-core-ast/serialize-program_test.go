package ast

import (
	"reflect"
	"testing"
)

// TestFunctionalSerializeFieldCounts fails when a type the serializer writes field by
// field gains or loses a field, so that the new field is not left out of the
// serialized form, as CXFunction.ListOfSlots and EscapeInputs once were.
// Update serialize-program.go, serializeFormatVersion and docs/IR.md, then the count.
func TestFunctionalSerializeFieldCounts(t *testing.T) {
	counts := []struct {
		value  interface{}
		fields int
	}{
		{CXProgram{}, 67}, // ProgramStepLimit, ProgramStepCount, ProgramDebugGoStack, ProgramSourcePath, the host providers, the osproc runners and state, the output writers, the exit, stop and wait fields, the run state, the heap sizes and ratios, the assert result, the terminal, net and file state, the host ABI and the registered libraries are not written
		{StackSegmentStruct{}, 3},
		{DataSegmentStruct{}, 2},
		{HeapSegmentStruct{}, 10}, // GlobalsOffset is compiler state and not written
		{CxIrState{}, 29},         // CxIrStateRunInvariant is run state and CxIrStateGlobalConstants, CxIrStateCompileTarget and CxIrStateCompileHost are compile state, not written
		{CXPackage{}, 8},
		{CXPackageMethodKey{}, 2},
		{CXStruct{}, 7},
		{CXFunction{}, 18},
		{CXFunctionSlot{}, 5},
		{CXExpression{}, 5},
		{CXAtomicOperator{}, 8},
		{CXLine{}, 4},
		{CXArgument{}, 18},
		{CXArgumentDebug{}, 3},
		{CXTypeSignature{}, 9},
		{CXTypeSignatureArray{}, 3},
		{CXTypeSignatureStruct{}, 2},
		{CXCall{}, 3},
		{CXLineMng{}, 11},
		{CXFunctionMng{}, 11},
	}
	for _, count := range counts {
		if got := reflect.TypeOf(count.value).NumField(); got != count.fields {
			t.Errorf("%T has %d fields, the serializer was written for %d", count.value, got, count.fields)
		}
	}
}
