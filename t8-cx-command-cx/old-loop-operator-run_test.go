package cx

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// oldLoopOperatorTestRegisterOnce registers toyfault, whose functions raise a
// runtime error and panic on the old loop, once.
var oldLoopOperatorTestRegisterOnce sync.Once

func oldLoopOperatorTestRegister(t *testing.T) {
	t.Helper()
	extensionTestRegister(t)
	oldLoopOperatorTestRegisterOnce.Do(func() {
		if err := extension.LibraryRegister(extension.Library{LibraryFunctions: []extension.Function{
			{FunctionName: "toyfault.Raise", FunctionInputs: "i32", FunctionRun: func(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
				if inputs[0].I32Get(prgrm) > 2 {
					ast.RuntimeFaultRaise(prgrm, errors.New("toy fault"))
				}
			}},
			{FunctionName: "toyfault.Panic", FunctionInputs: "i32", FunctionRun: func(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
				if inputs[0].I32Get(prgrm) > 2 {
					panic("toy panic")
				}
			}},
		}}); err != nil {
			t.Fatal(err)
		}
	})
}

// oldLoopOperatorTestPrograms run registered functions without a vm form,
// random and clock operators, with operands that are struct fields, slice
// and array elements, dereferences, globals and outputs on the heap.
var oldLoopOperatorTestPrograms = []struct {
	name   string
	args   []string
	source string
}{
	{"operands", []string{"--enable=toyhost"}, `package main

import "sys/toybind"
import "sys/toyhost"

type Pair struct {
	word  str
	count i32
}

var globalWord str = "global"

func main() { global globalWord
	var pair Pair
	pair.word = "field"
	pair.count = 3
	var words []str
	words = append(words, "slice")
	var fixed [2]str
	fixed[1] = "array"
	var pointer *Pair = &pair
	printf("%s %s %s %s\n", toybind.Upper(pair.word), toybind.Upper(words[0]), toybind.Upper(fixed[1]), toybind.Upper(pointer.word))
	globalWord = toyhost.Greeting(globalWord)
	printf("%s %d\n", globalWord, toybind.Sum(pair.count, pointer.count))
	pair.word = toybind.Upper(pair.word)
	words[0] = toybind.Upper(words[0])
	printf("%s %s\n", pair.word, words[0])
	var number i64
	var problem str
	number, problem = toybind.Parse("42")
	printf("%d [%s]\n", number, problem)
	var reversed []ui8 = toybind.Reverse([]ui8{1UB, 2UB, 3UB})
	printf("%d %d %d\n", reversed[0], reversed[1], reversed[2])
}
`},
	{"collections", []string{"--enable=toyhost", "--heap-initial=0"}, `package main

import "sys/toybind"
import "sys/toyhost"

func main() {
	var kept []str
	var bytes []ui8
	for i := 0; i < 3000; i++ {
		var greeting str = toyhost.Greeting(i32.str(i))
		if i % 300 == 0 {
			kept = append(kept, greeting)
		}
		bytes = append(bytes, i32.ui8(i % 200))
		bytes = toybind.Reverse(bytes)
	}
	printf("%d %s %s %d %d\n", len(kept), kept[0], kept[9], len(bytes), bytes[0])
}
`},
	{"fault", []string{"--enable=random,clock"}, `package main

import "sys/toyfault"
import "sys/time"

func step(i i32) {
	toyfault.Raise(i)
}

func main() {
	time.Sleep(1)
	i32.print(i32.rand(5, 6))
	for i := 0; i < 5; i++ {
		i32.print(i)
		step(i)
	}
}
`},
	{"panic", nil, `package main

import "sys/toyfault"

func main() {
	for i := 0; i < 5; i++ {
		i32.print(i)
		toyfault.Panic(i)
	}
}
`},
}

// On vm, a registered function without a vm form, and a random or clock
// operator, runs through its old loop handler on the memory of vm. Each
// program gives the output and exit code of the old loop, a runtime error and
// a panic in the handler included.
func TestFunctionalOldLoopOperatorRunMatchesOldLoop(t *testing.T) {
	oldLoopOperatorTestRegister(t)
	for _, program := range oldLoopOperatorTestPrograms {
		oldCode, oldOutput, vmCode, vmOutput := oldLoopOperatorTestRun(t, program.source, program.args)
		if strings.Contains(vmOutput, "cannot run on vm") || vmCode != oldCode || vmOutput != oldOutput {
			t.Errorf("%s: vm exit %d, output %q, old loop exit %d, output %q", program.name, vmCode, vmOutput, oldCode, oldOutput)
		}
	}
}

// oldLoopOperatorTestRun runs source with args on the old loop and on vm from
// one file, so an error names the same path, and returns both exit codes and
// outputs.
func oldLoopOperatorTestRun(t *testing.T, source string, args []string) (oldCode int, oldOutput string, vmCode int, vmOutput string) {
	t.Helper()
	dir := t.TempDir()
	program := filepath.Join(dir, "toy.cx")
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(executor string) (int, string) {
		var output bytes.Buffer
		arguments := append(append([]string{"--sandbox=" + dir, "--executor=" + executor}, args...), program)
		code := ProgramRun(arguments, ProgramRunOptions{ProgramRunOptionsStdoutWriter: &output, ProgramRunOptionsStderrWriter: &output})
		return code, output.String()
	}
	oldCode, oldOutput = run("old")
	vmCode, vmOutput = run("vm")
	return oldCode, oldOutput, vmCode, vmOutput
}
