//go:build !noregexp

package regexp

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

func newTestProgram() *ast.CXProgram {
	// OBJMODEL: state.CXProgramMng.CXProgramAlloc(), phase 4 #371.
	// Now a heap literal, site S1418.
	prgrm := &ast.CXProgram{
		Packages:       make(map[stringpool.StringGid]ast.CXPackageIndex),
		CurrentPackage: -1,
		// OBJMODEL: state.CXCallMng (manager storage) or []CXCallGid, phase 4 #366.
		// Now a slice of objects, site S1419.
		CallStack: make([]ast.CXCall, opcodetable.CallStackSize),
		Memory:    make([]byte, opcodetable.StackSize+ast.MinHeapSize()),
		Stack:     ast.StackSegmentStruct{Size: opcodetable.StackSize},
		Data:      ast.DataSegmentStruct{StartsAt: opcodetable.StackSize},
		Heap:      ast.HeapSegmentStruct{StartsAt: opcodetable.StackSize, Size: ast.MinHeapSize(), Pointer: opcodetable.NullHeapAddressOffset},
		CxIrState: &ast.CxIrState{},
	}
	prgrm.CxIrState.CxIrStateInit()
	PackageRegister(prgrm)
	return prgrm
}

func strValue(prgrm *ast.CXProgram, offset valuetypes.Pointer, s string) ast.CXValue {
	ast.StrAllocateAt(prgrm, offset, valuetypes.StrText(s))
	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureAlloc(), phase 4 #331.
	// Now a heap literal, site S1420.
	return ast.CXValue{Offset: offset, TypeSignature: &ast.CXTypeSignature{Offset: offset}}
}

// Compile and Find added a CXArgument to the program on every call. See #120.
func TestRegexpCallsDoNotGrowProgram(t *testing.T) {
	prgrm := newTestProgram()
	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureAlloc(), phase 4 #331.
	// Now a heap literal, site S1421.
	reg := ast.CXValue{Offset: 100, TypeSignature: &ast.CXTypeSignature{Offset: 100}}
	in := strValue(prgrm, 200, "abbbc")
	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureAlloc(), phase 4 #331.
	// Now a heap literal, site S1422.
	out := ast.CXValue{Offset: 300, TypeSignature: &ast.CXTypeSignature{Offset: 300}}
	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureAlloc(), phase 4 #331.
	// Now a heap literal, site S1423.
	errOut := ast.CXValue{Offset: 400, TypeSignature: &ast.CXTypeSignature{Offset: 400}}

	before := prgrm.CxIrState.CXArgumentMng.CXArgumentLen()
	for i := 0; i < 100; i++ {
		OpRegexpCompile(prgrm, []ast.CXValue{strValue(prgrm, 0, "b+")}, []ast.CXValue{reg, errOut})
		OpRegexpFind(prgrm, []ast.CXValue{reg, in}, []ast.CXValue{out})
	}
	if got := out.StrGet(prgrm); got != "bbb" {
		t.Fatalf("Find returned %q, want %q", got, "bbb")
	}
	if after := prgrm.CxIrState.CXArgumentMng.CXArgumentLen(); after != before {
		t.Errorf("CXArgs grew from %d to %d", before, after)
	}
}

// A failed Compile stored nil, and Find on it was a Go nil dereference. See #120.
func TestRegexpFindAfterFailedCompile(t *testing.T) {
	prgrm := newTestProgram()
	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureAlloc(), phase 4 #331.
	// Now a heap literal, site S1424.
	reg := ast.CXValue{Offset: 500, TypeSignature: &ast.CXTypeSignature{Offset: 500}}
	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureAlloc(), phase 4 #331.
	// Now a heap literal, site S1425.
	errOut := ast.CXValue{Offset: 600, TypeSignature: &ast.CXTypeSignature{Offset: 600}}
	OpRegexpCompile(prgrm, []ast.CXValue{strValue(prgrm, 0, "a(")}, []ast.CXValue{reg, errOut})
	if errOut.StrGet(prgrm) == "" {
		t.Fatal("Compile(\"a(\") returned no error")
	}
	if expression, found := Library.LibraryPool.StringPoolFind([]byte("a(")); found && Library.LibraryCompiledMng.CompiledGet(expression) != nil {
		t.Error("failed Compile stored a Regexp")
	}

	in := strValue(prgrm, 200, "abc")
	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureAlloc(), phase 4 #331.
	// Now a heap literal, site S1426.
	out := ast.CXValue{Offset: 300, TypeSignature: &ast.CXTypeSignature{Offset: 300}}
	OpRegexpFind(prgrm, []ast.CXValue{reg, in}, []ast.CXValue{out})
	if record := prgrm.RuntimeError; !record.RuntimeErrorRecordRaised || record.RuntimeErrorRecordCode != valuetypes.CXRuntimeError {
		t.Errorf("Find on a failed Regexp raised %+v, want CX_RUNTIME_ERROR", record)
	}
}
