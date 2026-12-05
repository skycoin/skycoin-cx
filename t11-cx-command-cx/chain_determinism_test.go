package cx

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin/src/cipher"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	astbuild "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	chain "github.com/skycoin/skycoin-cx/t5-cx-runtime-chain"
)

// chainEvidenceCapture uses a regular file: js/wasm under Node has no pipe.
func chainEvidenceCapture(test *testing.T, run func()) string {
	test.Helper()
	output, problem := os.CreateTemp(test.TempDir(), "stdout")
	if problem != nil {
		test.Fatal(problem)
	}
	previous := os.Stdout
	os.Stdout = output
	defer func() {
		os.Stdout = previous
		if problem := output.Close(); problem != nil {
			test.Error(problem)
		}
	}()
	run()
	content, problem := os.ReadFile(output.Name())
	if problem != nil {
		test.Fatal(problem)
	}
	return string(content)
}

func chainEvidenceGenesis(test *testing.T, spec chain.Spec, name string) (chain.Step, string) {
	test.Helper()
	chainTestCompile(test, spec, name)
	var step chain.Step
	var problem *chain.Refusal
	printed := chainEvidenceCapture(test, func() { step, problem = chain.StepGenesis(astbuild.AST, spec) })
	if problem != nil {
		test.Fatal(problem.RefusalMessage)
	}
	return step, printed
}

func chainEvidenceApply(test *testing.T, spec chain.Spec, state []byte, text string) (chain.Step, string) {
	test.Helper()
	call, problem := chain.CallParse(text)
	if problem != nil {
		test.Fatal(problem.RefusalMessage)
	}
	var step chain.Step
	printed := chainEvidenceCapture(test, func() { step, problem = chain.StepApply(state, spec, call) })
	if problem != nil {
		test.Fatal(problem.RefusalMessage)
	}
	return step, printed
}

// TestChainDeterminismEvidence exports old-loop measurements only when the
// CI collector asks for them. The collector runs this test alone, in a fresh
// test executable on each host. Neither fixtures nor signed logs are changed.
func TestChainDeterminismEvidence(test *testing.T) {
	directory := os.Getenv("CX_DETERMINISM_DIRECTORY")
	if directory == "" {
		test.Skip("run make determinism-evidence to export measurements")
	}
	spec := chainSpecDefault()
	var report strings.Builder
	var outputReport strings.Builder
	fmt.Fprintf(&report, "old-loop\t%d\t%d\n", valuetypes.PointerSize, spec.SpecLanguageVersion)
	writeStep := func(name string, step chain.Step) {
		fmt.Fprintf(&report, "%s\t%x\t%x\t%d\t0\t-\n", name, step.StepPreviousHash, step.StepHash, step.StepStepCount)
	}
	writeRefusal := func(name string, state []byte, step chain.Step, problem *chain.Refusal, want chain.RefusalCode) {
		test.Helper()
		if problem == nil || problem.RefusalCode != want || len(step.StepState) != 0 {
			test.Fatalf("%s: state length %d, refusal %v, want %d", name, len(step.StepState), problem, want)
		}
		hash := "-"
		unchanged := "-"
		if state != nil {
			hash = fmt.Sprintf("%x", sha256.Sum256(state))
			unchanged = "true"
		}
		// A refused step returns no count or candidate state. Do not invent
		// a zero count: the retained state's hash is identified explicitly.
		fmt.Fprintf(&report, "%s\t%s\t%s\t-\t%d\t%s\n", name, hash, hash, problem.RefusalCode, unchanged)
	}
	publicKey, secretKey := cipher.GenerateKeyPair()
	for _, name := range []string{"counter", "genetic", "slices", "contract"} {
		chainTestCompile(test, spec, name+".cx")
		var published []chain.Step
		var entries []chain.LogEntry
		var problem *chain.Refusal
		printed := chainEvidenceCapture(test, func() {
			published, entries, problem = chain.LogPublish(astbuild.AST, spec, chainTestCalls(test, name+".cx"), secretKey)
		})
		if problem != nil {
			test.Fatal(problem.RefusalMessage)
		}
		chainTestCompile(test, spec, name+".cx")
		var replayed []chain.Step
		reprinted := chainEvidenceCapture(test, func() { replayed, problem = chain.LogReplay(astbuild.AST, spec, entries, publicKey) })
		if problem != nil || len(replayed) != len(published) || printed != reprinted {
			test.Fatalf("%s: replay differs: %v", name, problem)
		}
		fmt.Fprintf(&outputReport, "[%s publish]\n%s[%s replay]\n%s", name, printed, name, reprinted)
		for sequence, step := range published {
			other := replayed[sequence]
			if step.StepHash != other.StepHash || step.StepStepCount != other.StepStepCount || !bytes.Equal(step.StepState, other.StepState) {
				test.Fatalf("%s/%d: replay differs", name, sequence)
			}
			writeStep(fmt.Sprintf("%s/%d", name, sequence), step)
		}
		if name == "counter" {
			entries[len(entries)-1].LogEntryStepCount++
			// Re-sign the false count: exercise replay, beyond signature checking.
			signature, signingError := cipher.SignHash(chain.LogEntryHash(entries[len(entries)-1]), secretKey)
			if signingError != nil {
				test.Fatal(signingError)
			}
			entries[len(entries)-1].LogEntrySignature = signature
			chainTestCompile(test, spec, name+".cx")
			chainEvidenceCapture(test, func() { _, problem = chain.LogReplay(astbuild.AST, spec, entries, publicKey) })
			writeRefusal("refusal/log-count", nil, chain.Step{}, problem, chain.RefusalCodeEntry)
		}
	}
	genesis, genesisOutput := chainEvidenceGenesis(test, spec, "loop.cx")
	fmt.Fprintf(&outputReport, "[loop genesis]\n%s", genesisOutput)
	before := append([]byte(nil), genesis.StepState...)
	for _, refusalCase := range []struct {
		name string
		spec chain.Spec
		call string
		code chain.RefusalCode
	}{
		{"refusal/call", spec, "bc.missing", chain.RefusalCodeCall},
		{"refusal/limit", spec, "bc.spin", chain.RefusalCodeStepLimit},
	} {
		call, problem := chain.CallParse(refusalCase.call)
		if problem != nil {
			test.Fatal(problem.RefusalMessage)
		}
		var step chain.Step
		chainEvidenceCapture(test, func() { step, problem = chain.StepApply(genesis.StepState, refusalCase.spec, call) })
		if !bytes.Equal(before, genesis.StepState) {
			test.Fatalf("%s changed its input state", refusalCase.name)
		}
		writeRefusal(refusalCase.name, before, step, problem, refusalCase.code)
	}
	exact := spec
	exact.SpecStepLimit = 505
	step, exactOutput := chainEvidenceApply(test, exact, before, "bc.count 100")
	fmt.Fprintf(&outputReport, "[loop exact limit]\n%s", exactOutput)
	if step.StepStepCount != 505 {
		test.Fatalf("exact limit: got %d steps", step.StepStepCount)
	}
	writeStep("limit/exact", step)
	exact.SpecStepLimit--
	call, _ := chain.CallParse("bc.count 100")
	var problem *chain.Refusal
	chainEvidenceCapture(test, func() { step, problem = chain.StepApply(before, exact, call) })
	if !bytes.Equal(before, genesis.StepState) {
		test.Fatal("one-less limit changed its input state")
	}
	writeRefusal("refusal/one-less", before, step, problem, chain.RefusalCodeStepLimit)
	var recoveryOutput string
	step, recoveryOutput = chainEvidenceApply(test, spec, before, "bc.count 3")
	fmt.Fprintf(&outputReport, "[loop recovery]\n%s", recoveryOutput)
	writeStep("recovery/count", step)
	other := spec
	other.SpecStackSize *= 2
	step, problem = chain.StepApply(before, other, call)
	writeRefusal("refusal/memory", before, step, problem, chain.RefusalCodeState)
	step, problem = chain.StepApply(before[:len(before)/2], spec, call)
	writeRefusal("refusal/damaged", before, step, problem, chain.RefusalCodeState)
	if !bytes.Equal(before, genesis.StepState) {
		test.Fatal("a refused apply changed its input state")
	}
	other = spec
	other.SpecLanguageVersion--
	_, problem = chain.SpecRead(chain.SpecWrite(other))
	writeRefusal("refusal/version", nil, chain.Step{}, problem, chain.RefusalCodeSpec)
	for _, sourceCase := range []struct {
		name   string
		source string
		code   chain.RefusalCode
	}{
		{"refusal/float", "package main\nfunc main() {\n var amount f64\n amount = 1.0D\n f64.print(amount)\n}\n", chain.RefusalCodeOperation},
		{"refusal/host", "package main\nimport \"sys/time\"\nfunc main() {\n i64.print(time.UnixNano())\n}\n", chain.RefusalCodeOperation},
		{"refusal/recursion", "package main\nfunc repeat() {\n repeat()\n}\nfunc main() {\n repeat()\n}\n", chain.RefusalCodeRecursion},
	} {
		initProgram()
		chain.SpecMemoryApply(spec)
		astbuild.TemporaryVariableCounter = 0
		compileRunSources(test, []string{"refused.cx"}, []string{sourceCase.source})
		chainEvidenceCapture(test, func() { step, problem = chain.StepGenesis(astbuild.AST, spec) })
		writeRefusal(sourceCase.name, nil, step, problem, sourceCase.code)
	}
	if err := os.WriteFile(filepath.Join(directory, "chain.tsv"), []byte(report.String()), 0o644); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "chain-spec.txt"), chain.SpecWrite(spec), 0o644); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "chain-output.txt"), []byte(outputReport.String()), 0o644); err != nil {
		test.Fatal(err)
	}
}
