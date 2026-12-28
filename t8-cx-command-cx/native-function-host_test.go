package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
)

// nativeHostCode is an opcode outside the opcode table, as the playground
// adds app.Rect and the other app functions.
const nativeHostCode = 4096

// A program that embeds CX adds an opcode through ast.NativeFunctionHost and
// a wrapper of ast.OpcodeDispatch, and a CX program calls it by name.
func TestFunctionalNativeFunctionHost(t *testing.T) {
	ast.NativeNames.NativeNameIndexAdd(nativeHostCode, "os.HostTwice")
	ast.NativeFunctionHost = func(prgrm *ast.CXProgram, code int) *ast.CXNativeFunction {
		if code != nativeHostCode {
			return nil
		}
		return &ast.CXNativeFunction{Opcode: code, Inputs: []*ast.CXArgument{ast.Param(valuetypes.I32)}, Outputs: []*ast.CXArgument{ast.Param(valuetypes.I32)}}
	}
	defer func() { ast.NativeFunctionHost = nil }()
	if !ast.NativeLinked(nativeHostCode) || ast.NativeLinked(nativeHostCode+1) {
		t.Fatal("NativeLinked does not ask NativeFunctionHost")
	}

	compileRunSources(t, []string{"host.cx"}, []string{`package main

import "sys/os"

func main() {
	test(os.HostTwice(21), 42, "a host opcode")
}
`})
	calls := 0
	core := ast.OpcodeDispatch
	ast.OpcodeDispatch = func(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
		if code != nativeHostCode {
			return core(prgrm, code, inputs, outputs)
		}
		calls++
		outputs[0].I32Set(prgrm, 2*inputs[0].I32Get(prgrm))
		return true
	}
	defer func() { ast.OpcodeDispatch = core }()
	if err := interpreter.RunCompiled(astbuild.AST, 0, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("the host opcode ran %d times, want 1", calls)
	}
}
