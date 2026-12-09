package programgenerator_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t10-cx-tools-programgenerator"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t7-cx-runtime-libraries"
	"github.com/skycoin/skycoin-cx/t8-cx-compiler-fullparsing"
)

// functionSetGetProgram is a program with the native packages, as
// SampleProgramGenerate makes it.
func functionSetGetProgram() *ast.CXProgram {
	fullparsing.CXCoreInit()
	prgrm := libraries.ProgramMake()
	libraries.PackagesRegister(prgrm)
	return prgrm
}

// FunctionSetGet gives the built-ins named, in order. The codes are those of
// opcode-definitions.go.
func TestFunctionalFunctionSetGetBuiltins(t *testing.T) {
	builtinNames := []opcodetable.CXBuiltinName{"i32.add", "bool.not", "i32.max"}
	wantOpcodes := []int{383, 133, 395}
	builtins := programgenerator.FunctionSetGet(functionSetGetProgram(), builtinNames)
	if len(builtins) != len(wantOpcodes) {
		t.Fatalf("got %d built-ins, want %d", len(builtins), len(wantOpcodes))
	}
	for i, builtin := range builtins {
		if builtin.Opcode != wantOpcodes[i] {
			t.Errorf("%s: opcode %d, want %d", builtinNames[i], builtin.Opcode, wantOpcodes[i])
		}
	}
}

// FunctionSetGet stops the generator on a name no built-in has. The test
// runs itself again to see the crash.
func TestFunctionalFunctionSetGetUnknownBuiltin(t *testing.T) {
	if os.Getenv("CX_TEST_FUNCTION_SET_GET_UNKNOWN") == "1" {
		programgenerator.FunctionSetGet(functionSetGetProgram(), []opcodetable.CXBuiltinName{"i32.none"})
		return
	}
	command := exec.Command(os.Args[0], "-test.run=^TestFunctionalFunctionSetGetUnknownBuiltin$")
	command.Env = append(os.Environ(), "CX_TEST_FUNCTION_SET_GET_UNKNOWN=1")
	if output, err := command.CombinedOutput(); err == nil {
		t.Errorf("a name no built-in has was accepted: %s", output)
	}
}
