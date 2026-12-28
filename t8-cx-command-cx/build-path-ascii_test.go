package cx

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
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
// directory whose path below the working folder is over 255 bytes. Without
// --core it takes the core next to cx, also in a directory outside the
// working folder that is not printable ASCII, which it warns about once.
func TestIntegrationBuildCorePathAscii(t *testing.T) {
	dir := sourceFilePathTemporaryDirectory(t)
	work := filepath.Join(dir, "work")
	sourceFilePathFilesWrite(t, work, map[string]string{"seven.cx": buildPathTestSource})
	longCoreDirectory := strings.Repeat("c", 250)
	if err := os.MkdirAll(filepath.Join(work, longCoreDirectory), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, refusal := range []struct {
		coreText string
		want     string
	}{
		{"café", "--core café: path \"café\" holds byte 0xc3 at offset 3"},
		{longCoreDirectory, "the core " + string(buildCoreFileName(nil)) + " in --core " + longCoreDirectory + ": path of"},
	} {
		output, succeeded := sourceFilePathRun(t, work, nil, buildCommand, "seven.cx", "-o", "seven", "--core", refusal.coreText)
		if succeeded || !strings.Contains(output, refusal.want) {
			t.Errorf("cx build --core %s succeeded %v, printed\n%s\nwant a refusal naming %q", refusal.coreText, succeeded, output, refusal.want)
		}
	}

	program := "seven-program"
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	for _, directoryName := range []string{"plain", "café"} {
		executableDirectory := filepath.Join(dir, directoryName)
		if err := os.MkdirAll(executableDirectory, 0o755); err != nil {
			t.Fatal(err)
		}
		buildTestCore(t, executableDirectory)
		executable := buildPathTestExecutableCopy(t, executableDirectory)
		build := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, work, "", buildCommand, "seven.cx", "-o", program)
		warningCount := strings.Count(string(build.stderr), "warning: host path "+strconv.Quote(executableDirectory)+" holds bytes that are not printable ASCII")
		if build.exitCode != valuetypes.CXSuccess || warningCount != strings.Count(directoryName, "é") {
			t.Errorf("cx in %s did not build with the core beside it, or warned %d times: exit %d\n%s", directoryName, warningCount, build.exitCode, build.stderr)
		}
	}
}

// cx build --target=llvm takes a temporary directory and a user cache that
// are not printable ASCII, as system paths above the project, and warns
// once about each (dev group 2026-12-09). It refuses an -o whose LLVM module
// beside it is over 255 bytes below the working folder. Stand-in scripts take
// the place of clang and tinygo.
func TestIntegrationBuildLlvmPathAscii(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in toolchain is a shell script")
	}
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	dir := sourceFilePathTemporaryDirectory(t)
	work := filepath.Join(dir, "work")
	for _, name := range []string{"clang", "tinygo"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(buildLlvmToolchainStandInScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	nonAsciiDirectory, plainDirectory := filepath.Join(dir, "café"), filepath.Join(dir, "plain")
	for _, directory := range []string{nonAsciiDirectory, plainDirectory} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sourceFilePathFilesWrite(t, work, map[string]string{"seven.cx": buildPathTestSource})
	callsLog := filepath.Join(dir, "calls.txt")
	build := func(temporaryDirectory string, cacheHome string, arguments ...string) (executionRecordRun, string) {
		t.Helper()
		if err := os.WriteFile(callsLog, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		environment := []string{"CX_TEST_RUN_MAIN=1", buildLlvmClangEnv + "=" + filepath.Join(dir, "clang"), buildLlvmTinygoEnv + "=" + filepath.Join(dir, "tinygo"), buildLlvmTinygoFlagsEnv + "=",
			"CX_STAND_IN_LOG=" + callsLog, "CX_STAND_IN_TRIPLE=x86_64-unknown-linux",
			"TMPDIR=" + temporaryDirectory, "XDG_CACHE_HOME=" + cacheHome, "HOME=" + cacheHome}
		run := executionRecordProcess(t, executable, environment, work, "", append([]string{buildCommand, "--target=" + buildTargetLlvm, "seven.cx"}, arguments...)...)
		calls, err := os.ReadFile(callsLog)
		if err != nil {
			t.Fatal(err)
		}
		return run, string(calls)
	}
	warning := "warning: host path " + strconv.Quote(nonAsciiDirectory) + " holds bytes that are not printable ASCII"

	run, calls := build(plainDirectory, nonAsciiDirectory, "-o", "seven")
	if run.exitCode != valuetypes.CXSuccess || !strings.Contains(calls, " -c ") || strings.Count(string(run.stderr), warning) != 1 {
		t.Errorf("a non-ASCII user cache: exit %d\n%s\ncalls\n%s\nwant one warning and the runtime compiled into the cache", run.exitCode, run.stderr, calls)
	}
	for _, linkerFlag := range []string{"--llvm-linker=clang", "--llvm-linker=tinygo"} {
		run, _ := build(nonAsciiDirectory, plainDirectory, linkerFlag, "-o", "seven")
		if run.exitCode != valuetypes.CXSuccess || strings.Count(string(run.stderr), warning) != 1 {
			t.Errorf("%s with a non-ASCII TMPDIR: exit %d\n%s\nwant one warning naming %q and a build", linkerFlag, run.exitCode, run.stderr, nonAsciiDirectory)
		}
	}
	longOutput := strings.Repeat("o", 254)
	if run, _ := build(plainDirectory, plainDirectory, "-o", longOutput); run.exitCode == valuetypes.CXSuccess || !strings.Contains(string(run.stderr), "the LLVM module beside -o "+longOutput+": path of 257 bytes is longer than 255") {
		t.Errorf("an -o of %d bytes: exit %d\n%s\nwant the LLVM module refused", len(longOutput), run.exitCode, run.stderr)
	}
}
