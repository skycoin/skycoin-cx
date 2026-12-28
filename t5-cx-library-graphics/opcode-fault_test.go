//go:build cxfx

package graphics

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// opcodeFaultProgram is a program whose memory starts with the i32 value 2.
func opcodeFaultProgram() (*ast.CXProgram, []ast.CXValue, []ast.CXValue) {
	memory := make([]byte, 64)
	memory[0] = 2
	return &ast.CXProgram{Memory: memory, CallStack: make([]ast.CXCall, 1), CxIrState: &ast.CxIrState{}}, []ast.CXValue{{Offset: 0}, {Offset: 0}, {Offset: 8}}, []ast.CXValue{{Offset: 16}}
}

// More than one object in a call is a runtime error of the program and does
// not panic in the host, before the driver is called.
func TestFunctionalObjectCountFault(t *testing.T) {
	for opcodeName, opcode := range map[string]func(*ast.CXProgram, []ast.CXValue, []ast.CXValue){
		"DeleteTextures":      OpGlDeleteTextures,
		"GenTextures":         OpGlGenTextures,
		"DeleteBuffers":       OpGlDeleteBuffers,
		"GenBuffers":          OpGlGenBuffers,
		"ShaderSource":        OpGlShaderSource,
		"DeleteRenderbuffers": OpGlDeleteRenderbuffers,
		"GenRenderbuffers":    OpGlGenRenderbuffers,
		"DeleteFramebuffers":  OpGlDeleteFramebuffers,
		"GenFramebuffers":     OpGlGenFramebuffers,
		"DeleteVertexArrays":  OpGlDeleteVertexArrays,
		"GenVertexArrays":     OpGlGenVertexArrays,
	} {
		prgrm, inputs, outputs := opcodeFaultProgram()
		opcode(prgrm, inputs, outputs)
		if !prgrm.RuntimeFaultRaised() || prgrm.RuntimeError.RuntimeErrorRecordPanicValue != any(valuetypes.CXRuntimeNotImplemented) {
			t.Errorf("%s of 2 objects gives %v", opcodeName, prgrm.RuntimeError.RuntimeErrorRecordPanicValue)
		}
	}
}

// A picture that is no picture is a runtime error of the program.
func TestFunctionalPictureDecodeFault(t *testing.T) {
	prgrm, _, _ := opcodeFaultProgram()
	if pixels, _, _, _ := decodeImg(prgrm, decodeTestFile(t, []byte("no picture")), false); len(pixels) != 0 || !prgrm.RuntimeFaultRaised() {
		t.Errorf("%d bytes, fault %v", len(pixels), prgrm.RuntimeError.RuntimeErrorRecordPanicValue)
	}
}
