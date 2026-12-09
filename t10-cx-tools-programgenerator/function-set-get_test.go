package programgenerator_test

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t10-cx-tools-programgenerator"
	"github.com/skycoin/skycoin-cx/t7-cx-runtime-libraries"
	"github.com/skycoin/skycoin-cx/t8-cx-compiler-fullparsing"
)

// FunctionSetGet gives the built-ins named, in order, and refuses a name no
// built-in has. The codes are those of opcode-definitions.go.
func TestFunctionalFunctionSetGetBuiltins(t *testing.T) {
	fullparsing.CXCoreInit()
	prgrm := libraries.ProgramMake()
	libraries.PackagesRegister(prgrm)
	builtinNames := []opcodetable.CXBuiltinName{"i32.add", "bool.not", "i32.max"}
	wantOpcodes := []int{383, 133, 395}
	builtins := programgenerator.FunctionSetGet(prgrm, builtinNames)
	if len(builtins) != len(wantOpcodes) {
		t.Fatalf("got %d built-ins, want %d", len(builtins), len(wantOpcodes))
	}
	for i, builtin := range builtins {
		if builtin.Opcode != wantOpcodes[i] {
			t.Errorf("%s: opcode %d, want %d", builtinNames[i], builtin.Opcode, wantOpcodes[i])
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a name no built-in has was accepted")
		}
	}()
	programgenerator.FunctionSetGet(prgrm, []opcodetable.CXBuiltinName{"i32.none"})
}
