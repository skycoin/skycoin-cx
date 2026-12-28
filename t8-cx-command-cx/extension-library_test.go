package cx

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// extensionTestRegisterOnce registers the toy library of these tests once,
// as a binding module registers before cx runs.
var extensionTestRegisterOnce sync.Once

// extensionTestCalls counts the calls of the old loop handler of
// toycount.Twice, so a test sees which executor ran it.
var extensionTestCalls int

// extensionTestRunEnds counts the runs that ended, the LibraryRunEnd of
// toyhost.
var extensionTestRunEnds int

func extensionTestRegister(t *testing.T) {
	t.Helper()
	extensionTestRegisterOnce.Do(func() {
		for _, library := range []extension.Library{
			{LibraryFunctions: []extension.Function{{
				FunctionName: "toycount.Twice", FunctionInputs: "i32", FunctionOutputs: "i32",
				FunctionRun: func(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
					extensionTestCalls++
					outputs[0].I32Set(prgrm, 2*inputs[0].I32Get(prgrm))
				},
				FunctionVmRun: func(memory []byte, block uint32) {
					valuetypes.I32Write(memory, valuetypes.Pointer(block+4), 2*valuetypes.I32Read(memory, valuetypes.Pointer(block)))
				},
			}}},
			{LibraryFunctions: []extension.Function{
				extension.Bind("toybind.Upper", extension.StrToStr(strings.ToUpper)),
				extension.Bind("toybind.Sum", extension.I32I32ToI32(func(first int32, second int32) int32 { return first + second })),
				extension.Bind("toybind.Parse", extension.StrToI64Err(func(text string) (int64, error) { return strconv.ParseInt(text, 10, 64) })),
				extension.Bind("toybind.Reverse", extension.BytesToBytes(func(content []byte) []byte { slices.Reverse(content); return content })),
				extension.Bind("toybind.Nothing", extension.NoneToErr(func() error { return nil })),
			}},
			{LibraryName: "toyhost", LibraryRunEnd: func() { extensionTestRunEnds++ }, LibraryFunctions: []extension.Function{{
				FunctionName: "toyhost.Greeting", FunctionInputs: "str", FunctionOutputs: "str",
				FunctionRun: func(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
					outputs[0].StrBytesSet(prgrm, append([]byte("hello "), inputs[0].StrBytesGet(prgrm)...))
				},
			}}},
		} {
			if err := extension.LibraryRegister(library); err != nil {
				t.Fatal(err)
			}
		}
	})
	if err := extension.LibraryRegister(extension.Library{LibraryFunctions: []extension.Function{{FunctionName: "toycount.Twice", FunctionRun: func(*ast.CXProgram, []ast.CXValue, []ast.CXValue) {}}}}); err == nil {
		t.Error("a name was registered twice")
	}
}

// extensionTestRun runs source with args through ProgramRun and returns its
// exit code and its output.
func extensionTestRun(t *testing.T, source string, args ...string) (int, string) {
	t.Helper()
	dir := t.TempDir()
	program := filepath.Join(dir, "toy.cx")
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	code := ProgramRun(append(append([]string{"--sandbox=" + dir}, args...), program), ProgramRunOptions{ProgramRunOptionsStdoutWriter: &output, ProgramRunOptionsStderrWriter: &output})
	return code, output.String()
}

// A function a binding module registers runs by name on the old loop and,
// through its vm form, on vm, with no change to the switch of the built-ins.
func TestFunctionalExtensionFunctionOldAndVm(t *testing.T) {
	extensionTestRegister(t)
	const source = "package main\n\nimport \"sys/toycount\"\n\nfunc main() {\n\ti32.print(toycount.Twice(21))\n}\n"
	for _, executor := range []string{"old", "vm"} {
		calls, runEnds := extensionTestCalls, extensionTestRunEnds
		code, output := extensionTestRun(t, source, "--executor="+executor)
		if code != 0 || output != "42\n" {
			t.Errorf("%s: exit %d, output %q", executor, code, output)
		}
		if extensionTestRunEnds != runEnds+1 {
			t.Errorf("%s: LibraryRunEnd ran %d times", executor, extensionTestRunEnds-runEnds)
		}
		if ran := extensionTestCalls - calls; (executor == "old") != (ran == 1) {
			t.Errorf("%s: the old loop handler ran %d times", executor, ran)
		}
	}
}

// A registered library that reaches the host runs only when --enable names
// it. A function without a vm form runs on vm through its old loop handler,
// its str output on the heap of vm.
func TestFunctionalExtensionLibraryEnable(t *testing.T) {
	extensionTestRegister(t)
	const source = "package main\n\nimport \"sys/toyhost\"\n\nfunc main() {\n\tvar text str = toyhost.Greeting(\"world\")\n\tprintf(\"%s\\n\", text)\n}\n"
	for _, run := range []struct {
		args   []string
		code   int
		output string
	}{
		{nil, valuetypes.CXRuntimeLibraryDisabled, "error: CX_RUNTIME_LIBRARY_DISABLED, library toyhost is not enabled, enable it with --enable=toyhost"},
		{[]string{"--enable=toyhost"}, 0, "hello world\n"},
		{[]string{"--enable=file,toyhost", "--disable=toyhost"}, valuetypes.CXRuntimeLibraryDisabled, "library toyhost is not enabled"},
		{[]string{"--enable=toyhost", "--executor=vm"}, 0, "hello world\n"},
		{nil, valuetypes.CXRuntimeLibraryDisabled, "library toyhost is not enabled"},
	} {
		code, output := extensionTestRun(t, source, run.args...)
		if code != run.code || !strings.Contains(output, run.output) {
			t.Errorf("%v: exit %d, output %q, want %d and %q", run.args, code, output, run.code, run.output)
		}
	}
}

// A plain Go function bound through an adapter runs with no handler of its
// own: strings, numbers, []ui8 and a Go error as a str that is "" for none.
func TestFunctionalExtensionAdapters(t *testing.T) {
	extensionTestRegister(t)
	const source = `package main

import "sys/toybind"

func main() {
	var number i64
	var problem str
	printf("%s %d\n", toybind.Upper("abc"), toybind.Sum(2, 3))
	number, problem = toybind.Parse("42")
	printf("%d [%s]\n", number, problem)
	number, problem = toybind.Parse("x")
	printf("%d [%s]\n", number, problem)
	var reversed []ui8 = toybind.Reverse([]ui8{1UB, 2UB, 3UB})
	printf("%d %d %d [%s]\n", reversed[0], reversed[1], reversed[2], toybind.Nothing())
}
`
	const want = "ABC 5\n42 []\n0 [strconv.ParseInt: parsing \"x\": invalid syntax]\n3 2 1 []\n"
	if code, output := extensionTestRun(t, source, "--executor=old"); code != 0 || output != want {
		t.Errorf("exit %d, output %q, want %q", code, output, want)
	}
}
