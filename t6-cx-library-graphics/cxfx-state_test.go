//go:build cxfx

package graphics

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// textTestProgram returns a program whose memory holds a pointer at offset 0
// to a str object with text, and the value that reads it.
func textTestProgram(text string) (*ast.CXProgram, ast.CXValue) {
	memory := make([]byte, 64+len(text))
	heapOffset := valuetypes.Pointer(32)
	valuetypes.ObjectPayloadWrite(memory, heapOffset, valuetypes.ObjectSizeCompute([]byte(text)), []byte(text))
	valuetypes.PtrWrite(memory, 0, heapOffset)
	return &ast.CXProgram{Memory: memory}, ast.CXValue{Offset: 0}
}

func TestCxfxTextNulTerminatedAllocations(t *testing.T) {
	prgrm, value := textTestProgram("projection")
	cxfxTextNulTerminated(ast.ProgramStringBytesRead(prgrm, &value))
	allocations := testing.AllocsPerRun(100, func() {
		cxfxTextNulTerminated(ast.ProgramStringBytesRead(prgrm, &value))
	})
	if allocations != 0 {
		t.Fatalf("a GL name allocates %v times", allocations)
	}
}

func TestCxfxTextViewAllocations(t *testing.T) {
	prgrm, value := textTestProgram("Score: 1234")
	var sink int
	allocations := testing.AllocsPerRun(100, func() {
		sink += len(stringpool.StringView(ast.ProgramStringBytesRead(prgrm, &value)))
	})
	if allocations != 0 {
		t.Fatalf("reading text allocates %v times", allocations)
	}
	if view := stringpool.StringView(ast.ProgramStringBytesRead(prgrm, &value)); view != "Score: 1234" {
		t.Fatalf("text is %q", view)
	}
}

func TestCxfxCallbackInputsAllocations(t *testing.T) {
	allocations := testing.AllocsPerRun(100, func() {
		cxfxCallbackInputsI32(0, 3)
		cxfxCallbackInputsI64(1, -1)
		cxfxCallbackInputsF64(2, 0.5)
	})
	if allocations != 0 {
		t.Fatalf("writing callback inputs allocates %v times", allocations)
	}
	if valuetypes.I32Read(cxfxState.CxfxCallbackInputs[0], 0) != 3 || valuetypes.I64Read(cxfxState.CxfxCallbackInputs[1], 0) != -1 || valuetypes.F64Read(cxfxState.CxfxCallbackInputs[2], 0) != 0.5 {
		t.Fatal("callback inputs read back wrong")
	}
}

func BenchmarkCxfxTextUniformName(b *testing.B) {
	prgrm, value := textTestProgram("projection")
	b.ReportAllocs()
	for b.Loop() {
		cxfxTextNulTerminated(ast.ProgramStringBytesRead(prgrm, &value))
	}
}
