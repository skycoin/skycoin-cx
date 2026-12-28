package cx

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-core-digest"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-tools-testrunner"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-printer"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

// executionRecordsFileName is the record file in tests/, see
// docs/ExecutionRecords.md.
const executionRecordsFileName = "execution-records.txt"

// executionRecordsOutputDirectory in tests/ holds the recorded stdout of
// every record, one file named by its output hash.
const executionRecordsOutputDirectory = "execution-records"

const executionRecordsOutputExtension = ".out"

// executionRecordsWriteEnv makes TestIntegrationExecutionRecords write the record file
// from the old loop instead of checking it. make records sets it.
const executionRecordsWriteEnv = "CX_EXECUTION_RECORDS_WRITE"

// executionRecordsImageEnv holds the cx arguments, joined by
// executionRecordsArgumentSeparator, that a child compiles into the program
// image cx build appends, deserializes and runs.
const executionRecordsImageEnv = "CX_EXECUTION_RECORDS_IMAGE"

// executionRecordsProgramHashEnv holds the cx arguments of a program whose
// program hash a child prints.
const executionRecordsProgramHashEnv = "CX_EXECUTION_RECORDS_PROGRAM_HASH"

// executionRecordsArgumentSeparator joins arguments in an environment
// variable. No argument holds it.
const executionRecordsArgumentSeparator = "\x1f"

// executionRecordsChildFailed is the exit code of an image child whose
// serialize or deserialize failed, outside the CX exit codes.
const executionRecordsChildFailed = 125

// executionRecordsFormatVersion is the version of the record file format.
const executionRecordsFormatVersion = 2

// executionRecordHashName names the hash of every hash in the record file.
// It is the hash of CX, so decision D23 changes it in t0-cx-core-digest for the
// cipher library and the records at once.
const executionRecordHashName = digest.CxHashName

var executionRecordForms = []executionRecordForm{executionRecordFormOld, executionRecordFormVm, executionRecordFormImageOld, executionRecordFormImageVm, executionRecordFormBuilt, executionRecordFormNative, executionRecordFormImageCore}

// executionRecordCallStack starts the call stack vm prints after a runtime
// error. A native program prints the error line and no call stack, so its
// output is checked against the recorded output cut there.
var executionRecordCallStack = []byte("\n===Callstack===\n")

// executionRecordStackOverflow matches the last line of a stack overflow.
// A native program stops at its own stack limit, not at the 1000 frames of
// vm, so its line may name another place and adds the limit (D143).
var executionRecordStackOverflow = regexp.MustCompile(`(?m)^error: [^\n]*:\d+, CX_RUNTIME_STACK_OVERFLOW_ERROR, stack overflow(, native stack limit \d+ bytes)?\n\z`)

// executionRecordReasons are the keys of the excluded section and their text.
var executionRecordReasons = map[string]string{
	"compile": "does not compile on its own: a compile error test, a file of a package, or a flag only test",
	"gui":     "opens a window (sys/gl, sys/glfw), needs the cxfx build and a display",
	"network": "uses the network and has no net replay record beside it, see docs/Networking.md",
	"random":  "prints random values",
	"clock":   "prints or depends on the clock",
	"process": "runs other cx programs",
	"shared":  "writes a fixed file that parallel runs share",
	"ast":     "prints the AST while it compiles, which a built program does not",
	"varies":  "two runs on the old loop print differently",
	"crash":   "the old loop crashes with a Go panic, which is a bug, not a result",
	"timeout": "does not finish in two minutes",
	"gostack": "prints a Go stack trace by design, which holds addresses",
	"path":    "prints the path of its source file, which has another separator on Windows",
}

// executionRecordSourcePatterns exclude programs by their source.
var executionRecordSourcePatterns = []struct {
	pattern *regexp.Regexp
	reason  string
}{
	{regexp.MustCompile(`"sys/(gl|glfw|gltext|al|cxfx)"`), "gui"},
	{regexp.MustCompile(`\bnet\.(TCP|UDP)(Listen|Dial)\b|"http"|\bhttp\.`), "network"},
	{regexp.MustCompile(`\.rand\b`), "random"},
	{regexp.MustCompile(`\btime\.(Unix|Now)`), "clock"},
	{regexp.MustCompile(`\bosproc\.Run(OutputSplit|Start)?\b`), "process"},
	{regexp.MustCompile(`\bos\.(Create|OpenReadWrite)\("[A-Za-z0-9_-]+\.tmp"\)`), "shared"},
}

// executionRecordExcludedByHand overrides the reason make records finds.
var executionRecordExcludedByHand = map[string]string{
	"--debug-go-stack test-debug-go-stack.cx": "gostack",
	"examples/errors.cx":                      "path",
	// Run without --enable=cipher, they stop with a runtime error that
	// names the file.
	"deprecated/test-cipher.cx": "path",
	"examples/cipher.cx":        "path",
}

// executionRecordsCxEnv names a cx binary, such as a TinyGo build, to run
// the old, vm, built, native and image-core forms with. The image-old and image-vm
// forms and the program hashes still run in the test binary.
const executionRecordsCxEnv = "CX_EXECUTION_RECORDS_CX"

// executionRecordReplaySuffix replaces .cx in the name of the replay record
// of the net library beside a program, see docs/Networking.md.
const executionRecordReplaySuffix = ".netreplay"

// TestIntegrationExecutionRecords checks every execution record of
// tests/execution-records.txt: each program runs on its input in every form
// and must print the recorded stdout and exit with the recorded code. With
// CX_EXECUTION_RECORDS_WRITE=1, as make records runs it, it writes the file
// from the old loop instead. See docs/ExecutionRecords.md.
func TestIntegrationExecutionRecords(t *testing.T) {
	harness := executionRecordHarnessNew(t)
	path := filepath.Join(harness.tests, executionRecordsFileName)
	if os.Getenv(executionRecordsWriteEnv) == "1" {
		executionRecordsWrite(t, harness, path)
		return
	}
	if testing.Short() {
		t.Skip("runs every recorded program in every form")
	}
	start := time.Now()
	file, err := executionRecordFileRead(path)
	if err != nil {
		t.Fatal(err)
	}

	listed := map[string]bool{}
	for _, record := range file.records {
		listed[record.name] = true
	}
	for _, exclusion := range file.excluded {
		if _, found := executionRecordReasons[exclusion.reason]; !found {
			t.Errorf("excluded %s: unknown reason %s", exclusion.name, exclusion.reason)
		}
		listed[exclusion.name] = true
	}
	programs := executionRecordPrograms(t, harness.tests)
	for _, program := range programs {
		if !listed[program] {
			t.Errorf("%s is neither recorded nor excluded, run make records", program)
		}
		delete(listed, program)
	}
	for name := range listed {
		t.Errorf("%s is listed in %s but is no program of tests/, run make records", name, executionRecordsFileName)
	}

	dir := t.TempDir()
	cores := buildTestCores(t, dir)
	clang := buildLlvmClang()
	imageCore := executionRecordImageCore(t, dir)

	type outcome struct {
		programHash string
		forms       map[executionRecordForm]executionRecordFormOutcome
		payload     int
	}
	outcomes := make([]outcome, len(file.records))
	limit := make(chan struct{}, runtime.NumCPU())
	var wait sync.WaitGroup
	for i, record := range file.records {
		wait.Add(1)
		limit <- struct{}{}
		go func() {
			defer wait.Done()
			defer func() { <-limit }()
			input := harness.inputOf(file.inputs, record.name)
			forms := map[executionRecordForm]executionRecordFormOutcome{}
			outcomes[i].programHash, _ = harness.programHash(record.name)
			forms[executionRecordFormOld] = executionRecordFormOutcome{run: harness.cx("old", record.name, input), applicable: true}
			vmRun := harness.cx("vm", record.name, input)
			if executionRecordVmOutside(vmRun) {
				forms[executionRecordFormVm] = executionRecordFormOutcome{note: "does not lower"}
				forms[executionRecordFormImageVm] = executionRecordFormOutcome{note: "does not lower"}
			} else {
				forms[executionRecordFormVm] = executionRecordFormOutcome{run: vmRun, applicable: true}
				forms[executionRecordFormImageVm] = executionRecordFormOutcome{run: harness.image("vm", record.name, input), applicable: true}
			}
			forms[executionRecordFormImageOld] = executionRecordFormOutcome{run: harness.image("old", record.name, input), applicable: true}
			switch {
			case executionRecordVmOutside(vmRun):
				forms[executionRecordFormNative] = executionRecordFormOutcome{note: "does not lower"}
			case executionRecordRunFlag(record.name) != "":
				forms[executionRecordFormNative] = executionRecordFormOutcome{note: "passes the run time flag " + executionRecordRunFlag(record.name)}
			case clang == "":
				forms[executionRecordFormNative] = executionRecordFormOutcome{note: "no clang on this machine, set " + buildLlvmClangEnv + " or install clang"}
			default:
				forms[executionRecordFormNative] = harness.native(dir, i, record.name, input)
			}
			switch {
			case executionRecordVmOutside(vmRun):
				forms[executionRecordFormImageCore] = executionRecordFormOutcome{note: "does not lower"}
			case executionRecordRunFlag(record.name) != "":
				forms[executionRecordFormImageCore] = executionRecordFormOutcome{note: "passes the run time flag " + executionRecordRunFlag(record.name)}
			case (len(input.arguments) > 0 || input.stdin != "") && os.Getenv(executionRecordsImageCoreEnv) != "":
				forms[executionRecordFormImageCore] = executionRecordFormOutcome{note: "takes arguments or stdin, which " + executionRecordsImageCoreEnv + " may not pass on"}
			default:
				forms[executionRecordFormImageCore] = harness.imageCore(dir, i, imageCore, record.name, input)
			}

			if flag := executionRecordRunFlag(record.name); flag != "" {
				forms[executionRecordFormBuilt] = executionRecordFormOutcome{note: "passes the run time flag " + flag}
			} else {
				output := filepath.Join(dir, fmt.Sprintf("program-%d", i))
				if runtime.GOOS == "windows" {
					output += ".exe"
				}
				buildArgs := append([]string{buildCommand}, strings.Fields(record.name)...)
				buildArgs = append(buildArgs, "-o", output, "--core", dir)
				build := executionRecordProcess(t, harness.cxExecutable, []string{"CX_TEST_RUN_MAIN=1"}, harness.directory(record.name), "", buildArgs...)
				switch {
				case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte("opcodes it does not include")):
					forms[executionRecordFormBuilt] = executionRecordFormOutcome{note: "uses opcodes outside the core"}
				case build.exitCode != valuetypes.CXSuccess && bytes.Contains(build.stderr, []byte(buildCoreCompilerRefusal)):
					forms[executionRecordFormBuilt] = executionRecordFormOutcome{note: "uses the compiler library, which no core links"}
				case build.exitCode != valuetypes.CXSuccess:
					forms[executionRecordFormBuilt] = executionRecordFormOutcome{run: build, applicable: true, note: "cx build failed"}
				default:
					if program, fileError := programrun.TrailerRead(programrun.TrailerFilePathText(output)); fileError == nil {
						outcomes[i].payload = len(program)
					}
					var env []string
					if input.replayPath != "" {
						env = append(env, "CX_NET_REPLAY="+input.replayPath)
					}
					forms[executionRecordFormBuilt] = executionRecordFormOutcome{run: executionRecordProcess(t, output, env, harness.directory(record.name), input.stdin, input.arguments...), applicable: true}
					os.Remove(output)
				}
			}
			outcomes[i].forms = forms
		}()
	}
	wait.Wait()

	checked := map[executionRecordForm]int{}
	notApplicable := map[string]int{}
	var mismatches, staleProgram, staleSource int
	var payloads []int
	for i, record := range file.records {
		result := outcomes[i]
		input := harness.inputOf(file.inputs, record.name)
		if inputHash := executionRecordInputHash(input); inputHash != record.inputHash {
			t.Errorf("record %s: input hash %s, the inputs section gives %s, run make records", record.name, record.inputHash, inputHash)
		}
		if recordHash := executionRecordRecordHash(record); recordHash != record.recordHash {
			t.Errorf("record %s: record hash %s, its columns give %s", record.name, record.recordHash, recordHash)
		}
		if result.programHash != record.programHash {
			staleProgram++
		}
		if sourceHash, err := executionRecordSourceHash(harness.directory(record.name), record.name); err != nil || sourceHash != record.sourceHash {
			staleSource++
		}
		recorded, err := os.ReadFile(filepath.Join(harness.tests, executionRecordsOutputDirectory, record.outputHash+executionRecordsOutputExtension))
		if err != nil {
			t.Errorf("record %s: no recorded stdout: %v, run make records", record.name, err)
		} else if executionRecordHash(recorded) != record.outputHash {
			t.Errorf("record %s: the recorded stdout does not hash to its name %s", record.name, record.outputHash)
		}
		matches := func(form executionRecordForm, run executionRecordRun) bool {
			if run.timedOut || run.exitCode != record.exitCode {
				return false
			}
			if cut := bytes.Index(recorded, executionRecordCallStack); (form == executionRecordFormNative || form == executionRecordFormImageCore) && cut >= 0 {
				return executionRecordNativeMatches(run.stdout, append(recorded[:cut:cut], '\n'))
			}
			return executionRecordHash(run.stdout) == record.outputHash
		}
		for _, form := range executionRecordForms {
			outcome := result.forms[form]
			if !outcome.applicable {
				notApplicable[string(form)+" "+outcome.note]++
				continue
			}
			checked[form]++
			if matches(form, outcome.run) {
				continue
			}
			mismatches++
			run := outcome.run
			var problem string
			switch {
			case outcome.note != "":
				problem = fmt.Sprintf("%s, exit code %d, stderr %q", outcome.note, run.exitCode, lowerCompareClip(run.stderr))
			case run.timedOut:
				problem = "timed out"
			case run.exitCode != record.exitCode:
				problem = fmt.Sprintf("exit code %d, recorded %d", run.exitCode, record.exitCode)
			default:
				problem = "stdout differs from the record"
			}
			if line, got, want := executionRecordFirstDifference(run.stdout, recorded); line != 0 {
				problem += fmt.Sprintf(", first differing line %d: %q, recorded %q", line, got, want)
			}
			t.Errorf("record %s, form %s: %s", record.name, form, problem)
		}
		if result.payload > 0 {
			payloads = append(payloads, result.payload)
		}
	}

	var coreSizes []string
	for _, name := range slices.Sorted(maps.Keys(cores)) {
		if info, err := os.Stat(cores[name]); err == nil {
			coreSizes = append(coreSizes, fmt.Sprintf("%s %d", name, info.Size()))
		}
	}
	var checkedText, skippedText []string
	for _, form := range executionRecordForms {
		checkedText = append(checkedText, fmt.Sprintf("%s %d", form, checked[form]))
	}
	for _, key := range slices.Sorted(maps.Keys(notApplicable)) {
		skippedText = append(skippedText, fmt.Sprintf("%s %d", key, notApplicable[key]))
	}
	sort.Ints(payloads)
	t.Logf("%d records, %d excluded, %d mismatches in %s", len(file.records), len(file.excluded), mismatches, time.Since(start).Round(time.Second))
	t.Logf("runs checked by form: %s", strings.Join(checkedText, ", "))
	t.Logf("forms not run: %s", strings.Join(skippedText, ", "))
	if staleProgram > 0 || staleSource > 0 {
		t.Logf("%d records have another program hash and %d another source hash than the compiler or the source gives now, make records refreshes them", staleProgram, staleSource)
	}
	t.Logf("cores in bytes: %s", strings.Join(coreSizes, ", "))
	if len(payloads) > 0 {
		t.Logf("appended program bytes: min %d, median %d, max %d", payloads[0], payloads[len(payloads)/2], payloads[len(payloads)-1])
	}
}

// executionRecordsWrite runs every program of tests/ twice on the old loop
// and writes the record file, keeping the inputs section of the old one.
func executionRecordsWrite(t *testing.T, harness executionRecordHarness, path string) {
	file := executionRecordFile{inputs: map[string]executionRecordInput{}}
	if old, err := executionRecordFileRead(path); err == nil {
		file.inputs = old.inputs
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	programs := executionRecordPrograms(t, harness.tests)
	type outcome struct {
		record executionRecord
		stdout []byte
		reason string
	}
	outcomes := make([]outcome, len(programs))
	limit := make(chan struct{}, runtime.NumCPU())
	var wait sync.WaitGroup
	for i, program := range programs {
		wait.Add(1)
		limit <- struct{}{}
		go func() {
			defer wait.Done()
			defer func() { <-limit }()
			outcomes[i].reason = executionRecordReason(t, harness, program, harness.inputOf(file.inputs, program), &outcomes[i].record, &outcomes[i].stdout)
		}()
	}
	wait.Wait()
	var stdouts [][]byte
	for i := range programs {
		if reason, found := executionRecordExcludedByHand[programs[i]]; found {
			outcomes[i].reason = reason
		}
		if outcomes[i].reason != "" {
			file.excluded = append(file.excluded, executionRecordExclusion{reason: outcomes[i].reason, name: programs[i]})
			continue
		}
		file.records = append(file.records, outcomes[i].record)
		stdouts = append(stdouts, outcomes[i].stdout)
	}
	for name := range file.inputs {
		if !slices.Contains(programs, name) {
			t.Errorf("the inputs section names %s, which is no program of tests/", name)
		}
	}
	if t.Failed() {
		return
	}
	if err := executionRecordFileWrite(path, file); err != nil {
		t.Fatal(err)
	}
	outputs := filepath.Join(harness.tests, executionRecordsOutputDirectory)
	if err := os.RemoveAll(outputs); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(outputs, 0o755); err != nil {
		t.Fatal(err)
	}
	for i, record := range file.records {
		if err := os.WriteFile(filepath.Join(outputs, record.outputHash+executionRecordsOutputExtension), stdouts[i], 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("wrote %d records and %d exclusions to %s", len(file.records), len(file.excluded), path)
}

// executionRecordsProgramHashChild prints the program hash of the program
// args name and exits, with CXCompilationError when it does not compile.
func executionRecordsProgramHashChild(args []string) {
	libraryBuiltInRegister()
	options, _, sourceCode, sourceFiles, start := runStart(args)
	if !start || !parseProgram(options, sourceFilesCompileNames(sourceFiles), sourceCode) {
		os.Exit(valuetypes.CXCompilationError)
	}
	image, err := buildProgramImage()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(executionRecordsChildFailed)
	}
	fmt.Println(executionRecordHash(image))
	os.Exit(valuetypes.CXSuccess)
}

// executionRecordsImageChild runs args as cx does, except that the compiled
// program goes through the image cx build appends, as a built program
// loads it, before it runs.
func executionRecordsImageChild(args []string) {
	libraryBuiltInRegister()
	options, cxArgs, sourceCode, sourceFiles, start := runStart(args)
	if !start || !parseProgram(options, sourceFilesCompileNames(sourceFiles), sourceCode) {
		os.Exit(valuetypes.CXCompilationError)
	}
	image, err := buildProgramImage()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(executionRecordsChildFailed)
	}
	prgrm, err := ast.Deserialize(image, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(executionRecordsChildFailed)
	}
	printer.CompileErrorsRegister(prgrm)
	// The flags of the run, such as --net-replay, were set on the compiled program.
	prgrm.CxRunState.CxRunStateNetSource = astbuild.AST.CxRunState.CxRunStateNetSource
	astbuild.AST = prgrm
	runProgram(options, cxArgs, sourceCode)
	os.Exit(valuetypes.CXSuccess)
}

// executionRecordsChildArguments splits an argument environment variable.
func executionRecordsChildArguments(value string) []string {
	return strings.Split(value, executionRecordsArgumentSeparator)
}

// executionRecordsImageCoreEnv names a cx-core-image to run the image-core
// form with in place of the Go build, such as a TinyGo build or a script
// that runs one under wasmtime or QEMU, see docs/Microcontrollers.md.
const executionRecordsImageCoreEnv = "CX_EXECUTION_RECORDS_IMAGE_CORE"

// executionRecordsImageFlagsEnv holds cx flags for the image build of the
// image-core form, such as -stack-size=16K for a microcontroller.
const executionRecordsImageFlagsEnv = "CX_EXECUTION_RECORDS_IMAGE_FLAGS"

// testsProgramPathText returns the path of name, a program of tests/ named
// without its class folder, from this package's folder.
func testsProgramPathText(name string) string {
	tests := testrunner.DirectoryPathText(filepath.Join("..", "tests"))
	return filepath.Join(string(testrunner.ProgramDirectoryPathFind(tests, []string{name})), name)
}

// testsProgramDirectoryText returns the folder of tests a run of args runs
// in, the class folder that holds its first program, or tests itself.
func testsProgramDirectoryText(tests string, args []string) string {
	return string(testrunner.ProgramDirectoryPathFind(testrunner.DirectoryPathText(tests), args))
}
