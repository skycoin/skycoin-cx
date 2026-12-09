package cx

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	llvm "github.com/skycoin/skycoin-cx/t3-cx-compiler-llvm"
)

// buildPathTestSource is a program that needs only the core without system
// libraries.
const buildPathTestSource = "package main\n\nfunc main() {\n\ti32.print(7)\n}\n"

// buildPathTestExecutableCopy puts a copy of the test binary, which runs cx
// under CX_TEST_RUN_MAIN, in directory as cx, and returns its path.
func buildPathTestExecutableCopy(t *testing.T, directory string) string {
	t.Helper()
	executable := filepath.Join(directory, "cx")
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	content, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(executable, content, 0o755); err != nil {
		t.Fatal(err)
	}
	return executable
}

// cx build refuses a --core that is not a host path, and a core in a --core
// directory whose path is over 255 bytes. Without --core it takes the core
// next to cx, unless the directory of cx is not printable ASCII.
func TestIntegrationBuildCorePathAscii(t *testing.T) {
	dir := t.TempDir()
	sourceFilePathFilesWrite(t, dir, map[string]string{"seven.cx": buildPathTestSource})
	longCoreDirectory := filepath.Join(dir, strings.Repeat("c", max(1, 250-len(dir)-1)))
	if err := os.MkdirAll(longCoreDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, refusal := range []struct {
		coreText string
		want     string
	}{
		{"caf\u00e9", "--core caf\u00e9: path \"caf\u00e9\" holds byte 0xc3 at offset 3"},
		{longCoreDirectory, "the core " + string(buildCoreFileName(nil)) + " in --core " + longCoreDirectory + ": path of"},
	} {
		output, succeeded := sourceFilePathRun(t, dir, nil, buildCommand, "seven.cx", "-o", "seven", "--core", refusal.coreText)
		if succeeded || !strings.Contains(output, refusal.want) {
			t.Errorf("cx build --core %s succeeded %v, printed\n%s\nwant a refusal naming %q", refusal.coreText, succeeded, output, refusal.want)
		}
	}

	program := "seven-program"
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	for _, location := range []struct {
		directoryName string
		found         bool
	}{
		{"plain", true},
		{"caf\u00e9", false},
	} {
		executableDirectory := filepath.Join(dir, location.directoryName)
		if err := os.MkdirAll(executableDirectory, 0o755); err != nil {
			t.Fatal(err)
		}
		buildTestCore(t, executableDirectory)
		executable := buildPathTestExecutableCopy(t, executableDirectory)
		build := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, dir, "", buildCommand, "seven.cx", "-o", program)
		switch {
		case location.found && build.exitCode != valuetypes.CXSuccess:
			t.Errorf("cx in %s did not build with the core beside it: exit %d\n%s", location.directoryName, build.exitCode, build.stderr)
		case !location.found && (build.exitCode == valuetypes.CXSuccess || !strings.Contains(string(build.stderr), "no core "+string(buildCoreFileName(nil))+", which links the enabled libraries the program calls, next to cx")):
			t.Errorf("cx in %s built with the core beside it: exit %d\n%s", location.directoryName, build.exitCode, build.stderr)
		}
	}
}

// cx build --target=llvm refuses a temporary directory that is not printable
// ASCII for clang and for tinygo, refuses an -o whose LLVM module beside it
// is over 255 bytes, and compiles the runtime from source when the user
// cache is not printable ASCII. Stand-in scripts take the place of clang and
// tinygo.
func TestIntegrationBuildLlvmPathAscii(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in toolchain is a shell script")
	}
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, name := range []string{"clang", "tinygo"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(buildLlvmToolchainStandInScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	refusedDirectory, plainDirectory := filepath.Join(dir, "caf\u00e9"), filepath.Join(dir, "plain")
	for _, directory := range []string{refusedDirectory, plainDirectory} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sourceFilePathFilesWrite(t, dir, map[string]string{"seven.cx": buildPathTestSource})
	callsLog := filepath.Join(dir, "calls.txt")
	build := func(temporaryDirectory string, cacheHome string, arguments ...string) (executionRecordRun, string) {
		t.Helper()
		if err := os.WriteFile(callsLog, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		environment := []string{"CX_TEST_RUN_MAIN=1", buildLlvmClangEnv + "=" + filepath.Join(dir, "clang"), buildLlvmTinygoEnv + "=" + filepath.Join(dir, "tinygo"), buildLlvmTinygoFlagsEnv + "=",
			"CX_STAND_IN_LOG=" + callsLog, "CX_STAND_IN_TRIPLE=x86_64-unknown-linux",
			"TMPDIR=" + temporaryDirectory, "XDG_CACHE_HOME=" + cacheHome, "HOME=" + cacheHome}
		run := executionRecordProcess(t, executable, environment, dir, "", append([]string{buildCommand, "--target=" + buildTargetLlvm, "seven.cx"}, arguments...)...)
		calls, err := os.ReadFile(callsLog)
		if err != nil {
			t.Fatal(err)
		}
		return run, string(calls)
	}

	for _, linkerFlag := range []string{"--llvm-linker=clang", "--llvm-linker=tinygo"} {
		run, _ := build(refusedDirectory, plainDirectory, linkerFlag, "-o", "seven")
		if want := "temporary directory: path \"" + refusedDirectory; run.exitCode == valuetypes.CXSuccess || !strings.Contains(string(run.stderr), want) {
			t.Errorf("%s with a non-ASCII TMPDIR: exit %d\n%s\nwant a refusal naming %q", linkerFlag, run.exitCode, run.stderr, want)
		}
	}
	longOutput := filepath.Join(dir, strings.Repeat("o", 254-len(dir)))
	if run, _ := build(plainDirectory, plainDirectory, "-o", longOutput); run.exitCode == valuetypes.CXSuccess || !strings.Contains(string(run.stderr), "the LLVM module beside -o "+longOutput+": path of 258 bytes is longer than 255") {
		t.Errorf("an -o of %d bytes: exit %d\n%s\nwant the LLVM module refused", len(longOutput), run.exitCode, run.stderr)
	}
	run, calls := build(plainDirectory, refusedDirectory, "-o", "seven")
	if run.exitCode != valuetypes.CXSuccess || strings.Contains(calls, " -c ") || !strings.Contains(calls, string(filepath.Separator)+llvm.RuntimeFileName) {
		t.Errorf("a non-ASCII user cache: exit %d\n%s\ncalls\n%s\nwant one clang call that compiles the runtime source", run.exitCode, run.stderr, calls)
	}
	run, calls = build(plainDirectory, plainDirectory, "-o", "seven")
	if run.exitCode != valuetypes.CXSuccess || !strings.Contains(calls, " -c ") {
		t.Errorf("an ASCII user cache: exit %d\n%s\ncalls\n%s\nwant the runtime compiled into the cache", run.exitCode, run.stderr, calls)
	}
}
