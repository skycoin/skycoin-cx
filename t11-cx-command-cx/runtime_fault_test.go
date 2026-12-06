package cx

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	astbuild "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	interpreter "github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	chain "github.com/skycoin/skycoin-cx/t5-cx-runtime-chain"
)

// runtimeFaultProgram is a program that ends with one class of runtime
// fault, the exit code it gives and the -heap-max it runs with, 0 for the default.
type runtimeFaultProgram struct {
	name     string
	source   string
	exitCode int
	heapCap  valuetypes.Pointer
}

var runtimeFaultPrograms = []runtimeFaultProgram{
	{"divide-by-zero", "package main\nfunc d(a i32, b i32) (c i32) { c = a / b }\nfunc main() { i32.print(d(1, 0)) }\n", valuetypes.CXRuntimeError, 0},
	{"modulo-by-zero", "package main\nfunc main() { var a i64; var b i64; a = 7L; b = 0L; i64.print(a % b) }\n", valuetypes.CXRuntimeError, 0},
	{"slice-index-out-of-range", "package main\nfunc main() { var s []i32; s = append(s, 1); var i i32; i = 5; i32.print(s[i]) }\n", valuetypes.CXRuntimeSliceIndexOutOfRange, 0},
	{"array-index-negative", "package main\nfunc main() { var a [3]i32; var i i32; i = -1; a[i] = 5; i32.print(a[0]) }\n", valuetypes.CXRuntimeInvalidCast, 0},
	{"slice-insert-negative", "package main\nfunc main() { var s []i32; s = append(s, 1); s = insert(s, -1, 2); i32.print(len(s)) }\n", valuetypes.CXRuntimeInvalidCast, 0},
	{"str-substr-out-of-range", "package main\nimport \"sys/string\"\nfunc main() { string.PrintLine(string.SubstringByByteRange(\"abc\", 1, 9)) }\n", valuetypes.CXRuntimeSliceIndexOutOfRange, 0},
	{"str-parse-invalid", "package main\nimport \"sys/string\"\nfunc main() { i32.print(string.ParseDecimalI32(\"x1\")) }\n", valuetypes.CXRuntimeError, 0},
	{"stack-overflow", "package main\nfunc f(n i32) (r i32) { r = f(n + 1) }\nfunc main() { i32.print(f(0)) }\n", valuetypes.CXRuntimeStackOverflowError, 0},
	{"heap-exhausted", "package main\nfunc main() { var s []i32; for i := 0; i < 100000000; i++ { s = append(s, i) } }\n", valuetypes.CXRuntimeHeapExhaustedError, 8 << 20},
	{"assert", "package main\nfunc main() { panic(1, 2, \"one is not two\") }\n", valuetypes.CXAssert, 0},
}

// TestFunctionalRuntimeFaultRaised runs each fault class in process. The run returns
// with the runtime error recorded, and the error never reaches the recover
// of the run boundary, which only a Go panic, a bug, reaches.
func TestFunctionalRuntimeFaultRaised(t *testing.T) {
	initProgram()
	for _, p := range runtimeFaultPrograms {
		// A failed assert also clears a flag of the process, which the chain tests read.
		if p.exitCode == valuetypes.CXAssert {
			continue
		}
		t.Run(p.name, func(t *testing.T) {
			discardStdout(t)
			heapCap := opcodetable.HeapSizeMaxBytes
			if p.heapCap != 0 {
				opcodetable.HeapSizeMaxBytes = p.heapCap
			}
			defer func() { opcodetable.HeapSizeMaxBytes = heapCap }()
			compileRunSources(t, []string{p.name + ".cx"}, []string{p.source})
			prgrm := astbuild.AST
			if err := interpreter.RunCompiled(prgrm, 0, nil); err != nil {
				t.Fatalf("run returned %v, want a recorded runtime error", err)
			}
			record := prgrm.RuntimeError
			if !record.RuntimeErrorRecordRaised {
				t.Fatal("the run ended without a runtime error")
			}
			if record.RuntimeErrorRecordBackstop {
				t.Fatalf("a Go panic reached the run boundary: %v", record.RuntimeErrorRecordPanicValue)
			}
			if record.RuntimeErrorRecordCode != p.exitCode {
				t.Fatalf("runtime error code %d, want %d", record.RuntimeErrorRecordCode, p.exitCode)
			}
		})
	}
}

// TestIntegrationRuntimeFaultExitCode runs each fault class with cx. cx prints the CX
// error and exits with its code, and prints no Go panic or goroutine dump.
func TestIntegrationRuntimeFaultExitCode(t *testing.T) {
	dir := t.TempDir()
	for _, p := range runtimeFaultPrograms {
		t.Run(p.name, func(t *testing.T) {
			file := filepath.Join(dir, p.name+".cx")
			if err := os.WriteFile(file, []byte(p.source), 0o644); err != nil {
				t.Fatal(err)
			}
			args := []string{file}
			if p.heapCap != 0 {
				args = []string{"-heap-max", "8M", file}
			}
			cmd := exec.Command(os.Args[0], args...)
			cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
			out, err := cmd.CombinedOutput()
			var exitError *exec.ExitError
			if !errors.As(err, &exitError) {
				t.Fatalf("cx: %v, want exit code %d\n%s", err, p.exitCode, out)
			}
			if code := exitError.ExitCode(); code != p.exitCode {
				t.Fatalf("exit code %d, want %d\n%s", code, p.exitCode, out)
			}
			if text := string(out); strings.Contains(text, "goroutine ") || strings.Contains(text, "panic:") {
				t.Fatalf("cx printed a Go panic\n%s", out)
			}
		})
	}
}

// runtimeFaultChainSource keeps a counter and has a function for each
// runtime fault class a chain call can meet.
const runtimeFaultChainSource = `package bc

var counter i32
var values []i32

func add(amount i32) { global counter
	counter = counter + amount
}

func divide(divisor i32) { global counter
	counter = counter / divisor
}

func read(index i32) { global counter, values
	counter = values[index]
}

func overflow(index i32) {
	var frame [300000]i32
	frame[index] = index
}

func grow(count i32) { global values
	for i := 0; i < count; i++ {
		values = append(values, i)
	}
}

package cx

func main() {
}
`

// TestFunctionalRuntimeFaultChainCallRefused applies a call that faults to a chain
// state. The call is refused with a run refusal, the process keeps running,
// and the state is unchanged: a good call after it reaches the same hash as
// the same good call without the failed one.
func TestFunctionalRuntimeFaultChainCallRefused(t *testing.T) {
	spec := chainSpecDefault()
	// bc.grow fills the heap in about 80 million steps, past the default limit.
	spec.SpecStepLimit = 1_000_000_000
	initProgram()
	chain.SpecMemoryApply(spec)
	astbuild.TemporaryVariableCounter = 0
	compileRunSources(t, []string{"faults.cx"}, []string{runtimeFaultChainSource})
	var genesis chain.Step
	var problem *chain.Refusal
	captureStdout(t, func() { genesis, problem = chain.StepGenesis(astbuild.AST, spec) })
	if problem != nil {
		t.Fatalf("genesis: %s", problem.RefusalDescriptionText)
	}
	state := append([]byte(nil), genesis.StepState...)
	good, _ := chainTestApply(t, spec, genesis.StepState, "bc.add 5")
	for _, text := range []string{"bc.divide 0", "bc.read 3", "bc.read -1", "bc.overflow 0", "bc.grow 100000000"} {
		t.Run(text, func(t *testing.T) {
			call, problem := chain.CallParse(chain.CallLineText(text))
			if problem != nil {
				t.Fatal(problem.RefusalDescriptionText)
			}
			var step chain.Step
			captureStdout(t, func() { step, problem = chain.StepApply(genesis.StepState, spec, call) })
			if problem == nil || problem.RefusalCode != chain.RefusalCodeRun {
				t.Fatalf("call %s gave refusal %+v, want a run refusal", text, problem)
			}
			if step.StepState != nil {
				t.Fatalf("call %s gave a state", text)
			}
			if string(genesis.StepState) != string(state) {
				t.Fatalf("call %s changed the state it was applied to", text)
			}
			after, _ := chainTestApply(t, spec, genesis.StepState, "bc.add 5")
			if after.StepHash != good.StepHash {
				t.Fatalf("after call %s the good call reaches %x, want %x", text, after.StepHash, good.StepHash)
			}
		})
	}
}

// runtimeFaultLibraryProgram is a program that ends with the runtime error
// of a system library, run by cx with args. A replay record, when given, is
// written beside it and passed with --net-replay.
type runtimeFaultLibraryProgram struct {
	name    string
	source  string
	args    []string
	replay  string
	message string
}

const (
	runtimeFaultCipherRelease = "package main\nimport \"sys/cipher\"\nfunc main() { cipher.HashStateRelease(5); i32.print(1) }\n"
	runtimeFaultCipherFull    = "package main\nimport \"sys/cipher\"\nfunc main() { var h i32; for i := 0; i < 65; i++ { h = cipher.HashStateNew() }; i32.print(h) }\n"
	runtimeFaultNetUpdate     = "package main\nimport \"sys/net\"\nfunc main() { i32.print(7); i32.print(net.Update(0)) }\n"
	runtimeFaultReplayEmpty   = "[format] version\n1\n\n[updates] kind fields\n"
)

var runtimeFaultLibraryPrograms = []runtimeFaultLibraryProgram{
	{"cipher-release-invalid-old", runtimeFaultCipherRelease, []string{"--enable=cipher", "--executor=old"}, "", "cipher hash state is out of range"},
	{"cipher-release-invalid-vm", runtimeFaultCipherRelease, []string{"--enable=cipher", "--executor=vm"}, "", "cipher hash state is out of range"},
	{"cipher-write-invalid-old", "package main\nimport \"sys/cipher\"\nfunc main() { var b []ui8; cipher.HashStateWrite(7, b); i32.print(1) }\n", []string{"--enable=cipher", "--executor=old"}, "", "cipher hash state is out of range"},
	{"cipher-table-full-old", runtimeFaultCipherFull, []string{"--enable=cipher", "--executor=old"}, "", "cipher hash state table is full"},
	{"cipher-table-full-vm", runtimeFaultCipherFull, []string{"--enable=cipher", "--executor=vm"}, "", "cipher hash state table is full"},
	{"net-buffer-not-ui8", "package main\nimport \"sys/net\"\nvar buffer [8]i32\nfunc main() { global buffer\n\ti32.print(net.Read(1, 1, buffer, 0)) }\n", []string{"--enable=net", "--executor=old"}, "", "a net buffer must be a ui8 array"},
	{"terminal-buffer-not-ui8", "package main\nimport \"sys/os\"\nvar buffer [8]i32\nfunc main() { global buffer\n\ti32.print(os.ArgRead(0, buffer)) }\n", []string{"--enable=terminal", "--executor=old"}, "", "a terminal buffer must be a ui8 array"},
	{"net-replay-mismatch-old", runtimeFaultNetUpdate, []string{"--enable=net", "--executor=old"}, runtimeFaultReplayEmpty, "the net replay record has no such update"},
	{"net-replay-mismatch-vm", runtimeFaultNetUpdate, []string{"--enable=net", "--executor=vm"}, runtimeFaultReplayEmpty, "the net replay record has no such update"},
}

// TestIntegrationRuntimeFaultLibraryExitCode runs each library fault with cx. Where an
// assert ended the process with CXInternalError, cx now prints the runtime
// error and exits with CXRuntimeError, on the old loop and on vm alike.
func TestIntegrationRuntimeFaultLibraryExitCode(t *testing.T) {
	dir := t.TempDir()
	for _, p := range runtimeFaultLibraryPrograms {
		t.Run(p.name, func(t *testing.T) {
			file := filepath.Join(dir, p.name+".cx")
			if err := os.WriteFile(file, []byte(p.source), 0o644); err != nil {
				t.Fatal(err)
			}
			args := append([]string(nil), p.args...)
			if p.replay != "" {
				replay := filepath.Join(dir, p.name+".replay")
				if err := os.WriteFile(replay, []byte(p.replay), 0o644); err != nil {
					t.Fatal(err)
				}
				args = append(args, "--net-replay="+replay)
			}
			cmd := exec.Command(os.Args[0], append(args, file)...)
			cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
			out, err := cmd.CombinedOutput()
			var exitError *exec.ExitError
			if !errors.As(err, &exitError) || exitError.ExitCode() != valuetypes.CXRuntimeError {
				t.Fatalf("cx: %v, want exit code %d\n%s", err, valuetypes.CXRuntimeError, out)
			}
			text := string(out)
			if !strings.Contains(text, "CX_RUNTIME_ERROR, "+p.message) {
				t.Fatalf("cx printed no runtime error %q\n%s", p.message, out)
			}
			if strings.Contains(text, "assert failed") || strings.Contains(text, "goroutine ") {
				t.Fatalf("cx ended with an assert or a Go panic\n%s", out)
			}
		})
	}
}
