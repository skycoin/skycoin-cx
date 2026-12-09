package cx

import (
	"bytes"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-printer"
	chain "github.com/skycoin/skycoin-cx/t5-cx-runtime-chain"
	"github.com/skycoin/skycoin-cx/t7-cx-runtime-libraries"
)

// compileTimeIfSource keeps one branch of each #if. The branches not taken
// call functions that do not exist, which is no error since they are not
// compiled.
const compileTimeIfSource = `package main

const Mode i32 = 2

#if Mode == 2 {
func value() (out i32) {
	out = 22
}
} #else {
func value() (out i32) {
	out = missing()
}
}

func main() {
	#if Mode > 1 && cx.Version > 2600000000 {
		i32.print(value())
	} #else if cx.LibraryEnabled("net") {
		net.Nothing()
	} #else {
		alsoMissing()
	}
}
`

// compileTimeIfSourcePlain is compileTimeIfSource with the taken branches
// written plainly, on the same lines.
const compileTimeIfSourcePlain = `package main

const Mode i32 = 2


func value() (out i32) {
	out = 22
}






func main() {

		i32.print(value())





}
`

// compileTimeIfCompile compiles source as main.cx for target and returns the
// compile errors.
func compileTimeIfCompile(t *testing.T, target ast.CompileTarget, source string) []string {
	t.Helper()
	initProgram()
	astbuild.AST = libraries.ProgramMake()
	libraries.PackagesRegister(astbuild.AST)
	astbuild.AST.CxIrState.CxIrStateCompileTarget = target
	astbuild.TemporaryVariableCounter = 0
	var problems []string
	if err := compileSourceStrings([]ast.CXSourceFilePathText{"main.cx"}, []string{source}); err != nil {
		_, texts := printer.CompileErrorsCollect(astbuild.AST)
		for _, text := range texts {
			problems = append(problems, string(text))
		}
		if len(problems) == 0 {
			problems = append(problems, err.Error())
		}
	}
	astbuild.AST.CxIrState.CxIrStateMngGrowBoundary()
	astbuild.AST.CxIrState.StringPool.StringPoolFreeze()
	return problems
}

// compileTimeIfImage compiles source for target and returns its serialized
// program, without and with its memory.
func compileTimeIfImage(t *testing.T, target ast.CompileTarget, source string) [2][]byte {
	t.Helper()
	if problems := compileTimeIfCompile(t, target, source); problems != nil {
		t.Fatalf("compile errors: %q", problems)
	}
	var images [2][]byte
	for index, includeMemory := range []bool{false, true} {
		image, err := ast.CXProgramSerialize(astbuild.AST, includeMemory, nil)
		if err != nil {
			t.Fatal(err)
		}
		images[index] = image
	}
	return images
}

// TestFunctionalCompileTimeIfImageIdentical compiles a program with #if and the same
// program with its taken branches written plainly, in a run and in chain
// mode, and wants the same serialized program.
func TestFunctionalCompileTimeIfImageIdentical(t *testing.T) {
	for _, target := range []ast.CompileTarget{{}, {CompileTargetExecutor: "vm"}, {CompileTargetChain: true}} {
		withIf := compileTimeIfImage(t, target, compileTimeIfSource)
		plain := compileTimeIfImage(t, target, compileTimeIfSourcePlain)
		for index := range withIf {
			if !bytes.Equal(withIf[index], plain[index]) {
				t.Errorf("target %+v: image %d differs, %d bytes with #if and %d plain", target, index, len(withIf[index]), len(plain[index]))
			}
		}
	}
}

// TestFunctionalCompileTimeIfChainGenesis runs genesis of the program with #if and of
// the plain one in chain mode and wants the same hashes.
func TestFunctionalCompileTimeIfChainGenesis(t *testing.T) {
	spec := chainSpecDefault()
	var steps [2]chain.Step
	for index, source := range []string{compileTimeIfSource, compileTimeIfSourcePlain} {
		chain.SpecMemoryApply(spec)
		if problems := compileTimeIfCompile(t, ast.CompileTarget{CompileTargetChain: true}, source); problems != nil {
			t.Fatalf("compile errors: %q", problems)
		}
		var problem *chain.Refusal
		printed := captureStdout(t, func() { steps[index], problem = chain.StepGenesis(astbuild.AST, spec) })
		if problem != nil {
			t.Fatalf("genesis: %s", problem.RefusalDescriptionText)
		}
		if printed != "22\n" {
			t.Fatalf("genesis printed %q, want %q", printed, "22\n")
		}
	}
	if steps[0].StepPreviousHash != steps[1].StepPreviousHash || steps[0].StepHash != steps[1].StepHash {
		t.Fatalf("hashes with #if %x %x, plain %x %x", steps[0].StepPreviousHash, steps[0].StepHash, steps[1].StepPreviousHash, steps[1].StepHash)
	}
}

// TestFunctionalCompileTimeIfChainHostFact refuses cx.OS, cx.ARCH and cx.Executor in
// chain mode, also inside a branch not taken, and allows them otherwise.
func TestFunctionalCompileTimeIfChainHostFact(t *testing.T) {
	for _, test := range []struct {
		condition   string
		builtinText string
	}{
		{`cx.OS == "linux"`, "OS"},
		{`cx.ARCH != ""`, "ARCH"},
		{`cx.Executor == "vm" || true`, "Executor"},
		{`false && cx.OS == "js"`, "OS"},
	} {
		condition := test.condition
		refusal := "a chain program cannot read cx." + test.builtinText + " in #if"
		source := "package main\nfunc main() {\n\t#if " + condition + " {\n\t\ti32.print(1)\n\t}\n\t#if false {\n\t\t#if " + condition + " {\n\t\t}\n\t}\n}\n"
		problems := compileTimeIfCompile(t, ast.CompileTarget{CompileTargetChain: true}, source)
		if len(problems) != 2 || !strings.Contains(problems[0], "main.cx:3:6 the condition of #if is not constant: "+refusal) || !strings.Contains(problems[1], "main.cx:7:") || !strings.Contains(problems[1], refusal) {
			t.Errorf("%s in chain mode: %q", condition, problems)
		}
		if problems := compileTimeIfCompile(t, ast.CompileTarget{}, source); problems != nil {
			t.Errorf("%s outside chain mode: %q", condition, problems)
		}
	}
}

// TestFunctionalCompileTimeIfHostFacts selects branches by the target the compile is
// given and by the libraries enabled.
func TestFunctionalCompileTimeIfHostFacts(t *testing.T) {
	const source = `package main
func main() {
	#if cx.OS == "plan9" && cx.ARCH == "mips" {
		i32.print(1)
	} #else if cx.OS == "js" {
		i32.print(2)
	} #else {
		i32.print(3)
	}
	#if cx.Executor == "llvm" {
		i32.print(4)
	} #else if cx.Executor == "auto" {
		i32.print(5)
	}
	#if cx.ChainMode {
		i32.print(6)
	}
	#if cx.LibraryEnabled("cipher") {
		i32.print(7)
	}
}
`
	for _, test := range []struct {
		target  ast.CompileTarget
		cipher  bool
		printed string
	}{
		{ast.CompileTarget{CompileTargetOS: "plan9", CompileTargetArch: "mips"}, false, "1\n5\n"},
		{ast.CompileTarget{CompileTargetOS: "js", CompileTargetArch: "wasm", CompileTargetExecutor: "llvm"}, true, "2\n4\n7\n"},
		{ast.CompileTarget{CompileTargetOS: "plan9", CompileTargetArch: "386", CompileTargetExecutor: "vm"}, false, "3\n"},
	} {
		initProgram()
		astbuild.AST = libraries.ProgramMake()
		libraries.PackagesRegister(astbuild.AST)
		astbuild.AST.CxIrState.CxIrStateCompileTarget = test.target
		astbuild.AST.ProgramLibrariesEnabled[opcodetable.LibraryCodeCipher] = test.cipher
		if err := compileSourceStrings([]ast.CXSourceFilePathText{"main.cx"}, []string{source}); err != nil {
			t.Fatalf("%+v: %v", test.target, err)
		}
		printed := captureStdout(t, func() {
			if err := interpreter.RunCompiled(astbuild.AST, 0, nil); err != nil {
				t.Fatal(err)
			}
		})
		if printed != test.printed {
			t.Errorf("%+v: printed %q, want %q", test.target, printed, test.printed)
		}
	}
}

// TestFunctionalCompileTimeIfTypeErrors reports a type error in the taken branch and
// none in the branch not taken.
func TestFunctionalCompileTimeIfTypeErrors(t *testing.T) {
	const source = "package main\nfunc main() {\n\t#if true {\n\t\tvar x i32 = \"taken\"\n\t\ti32.print(x)\n\t} #else {\n\t\tvar y i32 = \"not taken\"\n\t}\n}\n"
	problems := compileTimeIfCompile(t, ast.CompileTarget{}, source)
	if len(problems) != 1 || !strings.Contains(problems[0], "main.cx:4:") {
		t.Fatalf("errors %q, want one at line 4", problems)
	}
}
