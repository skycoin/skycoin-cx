//go:build !noregexp

package cx

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	astbuild "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	regexp "github.com/skycoin/skycoin-cx/t4-cx-library-regexp"
	interpreter "github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	chain "github.com/skycoin/skycoin-cx/t5-cx-runtime-chain"
)

// runtimeFaultRegexpSource compiles the expression of each call, so the
// regexp library interns a new one per call.
const runtimeFaultRegexpSource = `package bc

import "sys/regexp"

var counter i32

func add(amount i32) { global counter
	counter = counter + amount
}

func compile(count i32) { global counter
	var r regexp.Regexp
	for i := 0; i < count; i++ {
		r = regexp.MustCompile(sprintf("a%dz", counter + i))
	}
	counter = counter + count
}

package cx

func main() {
}
`

// runtimeFaultRegexpPoolLimit lets the regexp pool hold room more
// expressions until the test ends.
func runtimeFaultRegexpPoolLimit(t *testing.T, room int) {
	pool := &regexp.Library.LibraryPool
	limit := pool.StringPoolSlotCountMax
	pool.StringPoolSlotCountMax = uint32(pool.StringPoolLen() + room)
	t.Cleanup(func() { pool.StringPoolSlotCountMax = limit })
}

// TestFunctionalRuntimeFaultRegexpPoolFull runs a program that compiles more new
// expressions than the regexp pool has room for. The run returns with the
// runtime error recorded, where an assert ended the process.
func TestFunctionalRuntimeFaultRegexpPoolFull(t *testing.T) {
	initProgram()
	discardStdout(t)
	compileRunSources(t, []string{"regexp-pool.cx"}, []string{"package main\nimport \"sys/regexp\"\nfunc main() { var r regexp.Regexp; for i := 0; i < 8; i++ { r = regexp.MustCompile(sprintf(\"pool%dfull\", i)) } }\n"})
	runtimeFaultRegexpPoolLimit(t, 4)
	prgrm := astbuild.AST
	if err := interpreter.RunCompiled(prgrm, 0, nil); err != nil {
		t.Fatalf("run returned %v, want a recorded runtime error", err)
	}
	record := prgrm.RuntimeError
	if !record.RuntimeErrorRecordRaised || record.RuntimeErrorRecordBackstop || record.RuntimeErrorRecordCode != valuetypes.CXRuntimeError {
		t.Fatalf("runtime error %+v, want CXRuntimeError raised without the backstop", record)
	}
	if text := fmt.Sprint(record.RuntimeErrorRecordPanicValue); text != "the regexp expression pool is full" {
		t.Fatalf("runtime error value %q", text)
	}
}

// TestFunctionalRuntimeFaultRegexpPoolFullExistingExpression fills the regexp
// pool and compiles an expression it holds, which still compiles. Only the
// next new expression is the runtime error.
func TestFunctionalRuntimeFaultRegexpPoolFullExistingExpression(t *testing.T) {
	initProgram()
	compileRunSources(t, []string{"regexp-existing.cx"}, []string{"package main\nimport \"sys/regexp\"\nfunc main() { var r regexp.Regexp; for i := 0; i < 4; i++ { r = regexp.MustCompile(sprintf(\"existing%dheld\", i)) }; r = regexp.MustCompile(\"existing0held\"); printf(\"existing compiled\\n\"); r = regexp.MustCompile(\"existing4new\"); printf(\"new compiled\\n\") }\n"})
	runtimeFaultRegexpPoolLimit(t, 4)
	prgrm := astbuild.AST
	var runError error
	printed := captureStdout(t, func() { runError = interpreter.RunCompiled(prgrm, 0, nil) })
	if runError != nil || !prgrm.RuntimeError.RuntimeErrorRecordRaised {
		t.Fatalf("run returned %v, runtime error %+v, want a recorded runtime error", runError, prgrm.RuntimeError)
	}
	if !strings.Contains(printed, "existing compiled\n") || strings.Contains(printed, "new compiled") {
		t.Fatalf("printed %q, want the existing expression compiled and the new one refused", printed)
	}
}

// TestFunctionalRuntimeFaultRegexpPoolFullChainCallRefused fills the regexp pool, which
// a node keeps across calls, from a chain call. The call is refused with a
// run refusal, the state is unchanged and the node goes on.
func TestFunctionalRuntimeFaultRegexpPoolFullChainCallRefused(t *testing.T) {
	spec := chainSpecDefault()
	initProgram()
	chain.SpecMemoryApply(spec)
	astbuild.TemporaryVariableCounter = 0
	compileRunSources(t, []string{"regexp-chain.cx"}, []string{runtimeFaultRegexpSource})
	var genesis chain.Step
	var problem *chain.Refusal
	captureStdout(t, func() { genesis, problem = chain.StepGenesis(astbuild.AST, spec) })
	if problem != nil {
		t.Fatalf("genesis: %s", problem.RefusalDescriptionText)
	}
	state := append([]byte(nil), genesis.StepState...)
	good, _ := chainTestApply(t, spec, genesis.StepState, "bc.add 5")
	runtimeFaultRegexpPoolLimit(t, 2)
	call, problem := chain.CallParse("bc.compile 3")
	if problem != nil {
		t.Fatal(problem.RefusalDescriptionText)
	}
	var step chain.Step
	printed := captureStdout(t, func() { step, problem = chain.StepApply(genesis.StepState, spec, call) })
	if problem == nil || problem.RefusalCode != chain.RefusalCodeRun || step.StepState != nil {
		t.Fatalf("bc.compile 3 gave refusal %+v, want a run refusal and no state", problem)
	}
	if !strings.Contains(printed, "the regexp expression pool is full") {
		t.Fatalf("bc.compile 3 printed %q, want the full regexp pool", printed)
	}
	if string(genesis.StepState) != string(state) {
		t.Fatal("bc.compile 3 changed the state it was applied to")
	}
	after, _ := chainTestApply(t, spec, genesis.StepState, "bc.add 5")
	if after.StepHash != good.StepHash {
		t.Fatalf("after bc.compile 3 the good call reaches %x, want %x", after.StepHash, good.StepHash)
	}
}

// TestIntegrationRuntimeFaultLibraryNative builds each library fault that runs on vm
// with cx build --target=llvm. The native executable prints the first line
// vm prints and exits with CXRuntimeError. It needs clang.
func TestIntegrationRuntimeFaultLibraryNative(t *testing.T) {
	cc := llvmTestClang(t)
	dir := t.TempDir()
	for _, p := range runtimeFaultLibraryPrograms {
		if !strings.HasSuffix(p.name, "-vm") {
			continue
		}
		t.Run(p.name, func(t *testing.T) {
			file := filepath.Join(dir, p.name+".cx")
			executable := filepath.Join(dir, p.name+".exe")
			if err := os.WriteFile(file, []byte(p.source), 0o644); err != nil {
				t.Fatal(err)
			}
			build := exec.Command(os.Args[0], "build", "--enable=cipher,net", "--target=llvm", file, "-o", executable)
			build.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1", "CX_CLANG="+cc)
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("cx build: %v\n%s", err, out)
			}
			run := exec.Command(executable)
			if p.replay != "" {
				replay := filepath.Join(dir, p.name+".replay")
				if err := os.WriteFile(replay, []byte(p.replay), 0o644); err != nil {
					t.Fatal(err)
				}
				run.Env = append(os.Environ(), "CX_NET_REPLAY="+replay)
			}
			out, err := run.CombinedOutput()
			var exitError *exec.ExitError
			if !errors.As(err, &exitError) || exitError.ExitCode() != valuetypes.CXRuntimeError {
				t.Fatalf("native: %v, want exit code %d\n%s", err, valuetypes.CXRuntimeError, out)
			}
			if !strings.Contains(string(out), "CX_RUNTIME_ERROR, "+p.message) {
				t.Fatalf("native printed no runtime error %q\n%s", p.message, out)
			}
		})
	}
}
