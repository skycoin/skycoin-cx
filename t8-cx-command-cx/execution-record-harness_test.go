package cx

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-tools-testrunner"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-lower"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

// executionRecordHarness runs the test binary as cx. cxExecutable runs the
// forms that run cx itself, the test binary or the cx that
// executionRecordsCxEnv names.
type executionRecordHarness struct {
	t            *testing.T
	executable   string
	cxExecutable string
	tests        string
}

func executionRecordHarnessNew(t *testing.T) executionRecordHarness {
	tests, err := filepath.Abs(filepath.Join("..", "tests"))
	if err != nil {
		t.Fatal(err)
	}
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	cxExecutable := executable
	if path := os.Getenv(executionRecordsCxEnv); path != "" {
		cxExecutable = path
	}
	return executionRecordHarness{t: t, executable: executable, cxExecutable: cxExecutable, tests: tests}
}

// directory returns the folder name runs in, the class folder of tests/
// that holds its first program, or tests/ itself.
func (harness executionRecordHarness) directory(name string) string {
	return string(testrunner.ProgramDirectoryPathFind(testrunner.DirectoryPathText(harness.tests), strings.Fields(name)))
}

// cxArguments returns the cx arguments of name with the program arguments
// of input after them.
func (harness executionRecordHarness) cxArguments(name string, input executionRecordInput) []string {
	var args []string
	if input.replayPath != "" {
		args = append(args, "--net-replay="+input.replayPath)
	}
	return append(append(args, strings.Fields(name)...), input.arguments...)
}

// inputOf returns the input of name, with the replay record beside its first
// .cx file when there is one.
func (harness executionRecordHarness) inputOf(inputs map[string]executionRecordInput, name string) executionRecordInput {
	input := inputs[name]
	for _, arg := range strings.Fields(name) {
		if !strings.HasSuffix(arg, ".cx") {
			continue
		}
		replayPath := strings.TrimSuffix(arg, ".cx") + executionRecordReplaySuffix
		if replay, err := os.ReadFile(filepath.Join(harness.directory(name), replayPath)); err == nil {
			input.replayPath, input.replay = replayPath, replay
		}
		break
	}
	return input
}

// programHash compiles name in a child and returns the hash of the image cx
// build would append, or the child's exit code when it does not compile.
func (harness executionRecordHarness) programHash(name string) (string, executionRecordRun) {
	run := executionRecordProcess(harness.t, harness.executable, []string{executionRecordsProgramHashEnv + "=" + strings.Join(strings.Fields(name), executionRecordsArgumentSeparator)}, harness.directory(name), "")
	if run.exitCode != valuetypes.CXSuccess {
		return "", run
	}
	lines := strings.Fields(string(run.stdout))
	if len(lines) == 0 {
		return "", run
	}
	return lines[len(lines)-1], run
}

// cx runs cx with the executor on name.
func (harness executionRecordHarness) cx(executor string, name string, input executionRecordInput) executionRecordRun {
	args := append([]string{"--executor=" + executor}, harness.cxArguments(name, input)...)
	return executionRecordProcess(harness.t, harness.cxExecutable, []string{"CX_TEST_RUN_MAIN=1"}, harness.directory(name), input.stdin, args...)
}

// image runs name with the executor after a round trip through the image
// cx build appends.
func (harness executionRecordHarness) image(executor string, name string, input executionRecordInput) executionRecordRun {
	args := append([]string{"--executor=" + executor}, harness.cxArguments(name, input)...)
	return executionRecordProcess(harness.t, harness.executable, []string{executionRecordsImageEnv + "=" + strings.Join(args, executionRecordsArgumentSeparator)}, harness.directory(name), input.stdin)
}

// native builds name with cx build --target=llvm into dir and runs the
// executable on input. A program that calls a system library has no native
// form. It builds with --llvm-stack-guard, so a runaway recursion stops
// with the stack overflow of vm.
func (harness executionRecordHarness) native(dir string, index int, name string, input executionRecordInput) executionRecordFormOutcome {
	output := filepath.Join(dir, fmt.Sprintf("native-%d", index))
	if runtime.GOOS == "windows" {
		output += ".exe"
	}
	buildArgs := append([]string{buildCommand, "--target=" + buildTargetLlvm, "--llvm-stack-guard"}, strings.Fields(name)...)
	buildArgs = append(buildArgs, "-o", output)
	build := executionRecordProcess(harness.t, harness.cxExecutable, []string{"CX_TEST_RUN_MAIN=1"}, harness.directory(name), "", buildArgs...)
	switch {
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(buildLlvmCxirRefusal)):
		return executionRecordFormOutcome{note: "uses the cxir library, which has no native form"}
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(buildLlvmCompilerRefusal)):
		return executionRecordFormOutcome{note: "uses the compiler library, which has no native form"}
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(buildLlvmHostAbiRefusal)):
		return executionRecordFormOutcome{note: "uses the host ABI, which has no native form yet"}
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(buildLlvmHeapRefusal)):
		return executionRecordFormOutcome{note: "uses the heap or a str operation, which have no native form yet"}
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(buildLlvmHostRefusal)):
		return executionRecordFormOutcome{note: "reads the clock or calls os.Exit, which have no native form yet"}
	case build.exitCode != valuetypes.CXSuccess && executionRecordOldLoopOnlyRefused(build):
		return executionRecordFormOutcome{note: executionRecordOldLoopOnlyNote}
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(buildLlvmFloatMathRefusal)):
		return executionRecordFormOutcome{note: "uses float math such as sin, which has no native form yet"}
	case build.exitCode != valuetypes.CXSuccess:
		return executionRecordFormOutcome{run: build, applicable: true, note: "cx build --target=llvm failed"}
	}
	defer os.Remove(output)
	defer os.Remove(strings.TrimSuffix(output, ".exe") + buildLlvmExtension)
	var env []string
	if input.replayPath != "" {
		env = append(env, "CX_NET_REPLAY="+input.replayPath)
	}
	return executionRecordFormOutcome{run: executionRecordProcess(harness.t, output, env, harness.directory(name), input.stdin, input.arguments...), applicable: true}
}

// imageCore writes the image of name with cx build --target=image and runs
// it with runner, the image-core form.
func (harness executionRecordHarness) imageCore(dir string, index int, runner string, name string, input executionRecordInput) executionRecordFormOutcome {
	output := filepath.Join(dir, fmt.Sprintf("image-%d.cximage", index))
	buildArgs := append([]string{buildCommand, "--target=" + buildTargetImage}, strings.Fields(os.Getenv(executionRecordsImageFlagsEnv))...)
	buildArgs = append(buildArgs, strings.Fields(name)...)
	buildArgs = append(buildArgs, "-o", output)
	build := executionRecordProcess(harness.t, harness.cxExecutable, []string{"CX_TEST_RUN_MAIN=1"}, harness.directory(name), "", buildArgs...)
	switch {
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(buildImageHostAbiRefusal)):
		return executionRecordFormOutcome{note: "calls sys/cx_host_abi, which has no image form yet"}
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte("which cx-core-image does not link")):
		return executionRecordFormOutcome{note: "uses the file, net, compiler or host ABI library"}
	case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(programrun.ExecutorImageHeapRefusal)):
		return executionRecordFormOutcome{note: "uses the heap, which an image file cannot collect yet"}
	case build.exitCode != valuetypes.CXSuccess && executionRecordOldLoopOnlyRefused(build):
		return executionRecordFormOutcome{note: executionRecordOldLoopOnlyNote}
	case build.exitCode == valuetypes.CXRuntimeLibraryDisabled:
		return executionRecordFormOutcome{note: "is refused before it runs"}
	case build.exitCode != valuetypes.CXSuccess:
		return executionRecordFormOutcome{run: build, applicable: true, note: "cx build --target=image failed"}
	}
	defer os.Remove(output)
	return executionRecordFormOutcome{run: executionRecordProcess(harness.t, runner, nil, harness.directory(name), input.stdin, append([]string{output}, input.arguments...)...), applicable: true}
}

// executionRecordOldLoopOnlyNote is the note of a native or image-core form
// of a program that calls a function value or an operator that runs only
// on the old loop, such as a Go standard library binding, which cx build
// refuses (skycoin-cx#895).
const executionRecordOldLoopOnlyNote = "calls a function value or an operator with no vm form, which have no image or native form yet"

// executionRecordOldLoopOnlyRefused reports whether cx build refused build
// for a call executionRecordOldLoopOnlyNote describes.
func executionRecordOldLoopOnlyRefused(build executionRecordRun) bool {
	return bytes.Contains(build.stderr, []byte(lower.ReasonNames[lower.ReasonFunctionValueCallImage])) ||
		bytes.Contains(build.stderr, []byte(lower.ReasonNames[lower.ReasonOpcodeOutsideSubset]))
}
