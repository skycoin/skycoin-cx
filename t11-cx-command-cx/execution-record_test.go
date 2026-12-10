package cx

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-core-digest"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-tools-testrunner"
)

// executionRecordHash is the one hash function of the execution records.
func executionRecordHash(data []byte) string {
	sum := digest.CxHashOfBytes(data)
	return hex.EncodeToString(sum[:])
}

// executionRecordNativeMatches reports whether the stdout of a native run
// is the recorded stdout cut at the call stack, the stack overflow line
// aside.
func executionRecordNativeMatches(native []byte, recorded []byte) bool {
	if bytes.Equal(native, recorded) {
		return true
	}
	nativeAt := executionRecordStackOverflow.FindIndex(native)
	recordedAt := executionRecordStackOverflow.FindIndex(recorded)
	return nativeAt != nil && recordedAt != nil && bytes.Equal(native[:nativeAt[0]], recorded[:recordedAt[0]])
}

// executionRecord is one line of the records section.
type executionRecord struct {
	recordHash  string
	programHash string
	sourceHash  string
	inputHash   string
	outputHash  string
	exitCode    int
	name        string
}

// executionRecordRecordHash hashes the program, input and output hashes as
// 32 bytes each, then the exit code as a little endian int32.
func executionRecordRecordHash(record executionRecord) string {
	var data []byte
	for _, text := range []string{record.programHash, record.inputHash, record.outputHash} {
		digest, err := hex.DecodeString(text)
		if err != nil {
			return ""
		}
		data = append(data, digest...)
	}
	data = binary.LittleEndian.AppendUint32(data, uint32(int32(record.exitCode)))
	return executionRecordHash(data)
}

// executionRecordSourceHash hashes the .cx files a program names, in order,
// one after the other.
func executionRecordSourceHash(tests string, name string) (string, error) {
	var data []byte
	for _, arg := range strings.Fields(name) {
		if !strings.HasSuffix(arg, ".cx") {
			continue
		}
		source, err := os.ReadFile(filepath.Join(tests, arg))
		if err != nil {
			return "", err
		}
		data = append(data, source...)
	}
	return executionRecordHash(data), nil
}

// executionRecordPrograms lists each .cx file under tests/ alone, then each
// t1-cx-tools-programtest entry that passes flags or several files, without its executor
// flag, which the forms choose. A program is its cx arguments relative to
// tests/, or to the class folder that holds it, joined by spaces.
func executionRecordPrograms(t *testing.T, tests string) []string {
	seen := map[string]bool{}
	err := filepath.WalkDir(tests, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".cx") {
			name, err := filepath.Rel(tests, path)
			if err != nil {
				return err
			}
			name = filepath.ToSlash(name)
			for _, className := range testrunner.TestClassDirectoryNames {
				name = strings.TrimPrefix(name, string(className)+"/")
			}
			if seen[name] {
				t.Errorf("%s is in two class folders of tests/", name)
			}
			seen[name] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	harness, err := os.ReadFile(filepath.Join("..", "t1-cx-tools-programtest", "program-test-run.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, match := range lowerCompareHarnessRun.FindAllStringSubmatch(string(harness), -1) {
		var args []string
		files := 0
		for _, arg := range strings.Fields(match[1]) {
			if strings.HasPrefix(arg, "--executor=") {
				continue
			}
			if strings.HasSuffix(arg, ".cx") {
				files++
			}
			args = append(args, strings.TrimPrefix(arg, "./"))
		}
		if files > 0 && len(args) > 1 {
			seen[strings.Join(args, " ")] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// executionRecordProcess runs executable in dir with stdin and returns its
// stdout, stderr and exit code.
func executionRecordProcess(t *testing.T, executable string, env []string, dir string, stdin string, args ...string) executionRecordRun {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	run := executionRecordRun{stdout: stdout.Bytes(), stderr: stderr.Bytes(), timedOut: ctx.Err() != nil}
	if exitError, ok := err.(*exec.ExitError); ok {
		run.exitCode = exitError.ExitCode()
	} else if err != nil {
		t.Error(err)
	}
	return run
}

// executionRecordVmOutside reports whether run is vm refusing a program that
// does not lower.
func executionRecordVmOutside(run executionRecordRun) bool {
	return run.exitCode == valuetypes.CXRuntimeNotImplemented && bytes.Contains(run.stderr, []byte("cannot run on vm:"))
}

// executionRecordGoPanic reports whether run ended in a Go panic.
func executionRecordGoPanic(run executionRecordRun) bool {
	return bytes.Contains(run.stderr, []byte("goroutine ")) && bytes.Contains(run.stderr, []byte("panic"))
}

// executionRecordFirstDifference returns the first line, counted from 1,
// where got and want differ, and both lines.
func executionRecordFirstDifference(got, want []byte) (int, string, string) {
	gotLines := strings.SplitAfter(string(got), "\n")
	wantLines := strings.SplitAfter(string(want), "\n")
	for i := 0; i < len(gotLines) || i < len(wantLines); i++ {
		gotLine, wantLine := "(end of output)", "(end of output)"
		if i < len(gotLines) {
			gotLine = gotLines[i]
		}
		if i < len(wantLines) {
			wantLine = wantLines[i]
		}
		if gotLine != wantLine {
			return i + 1, gotLine, wantLine
		}
	}
	return 0, "", ""
}

// executionRecordReason fills record and stdout for program from two runs
// on the old loop, or returns the reason it is excluded.
func executionRecordReason(t *testing.T, harness executionRecordHarness, program string, input executionRecordInput, record *executionRecord, stdout *[]byte) string {
	for _, arg := range strings.Fields(program) {
		if arg == "-ast" {
			return "ast"
		}
		if !strings.HasSuffix(arg, ".cx") {
			continue
		}
		source, err := os.ReadFile(filepath.Join(harness.directory(program), arg))
		if err != nil {
			t.Fatal(err)
		}
		for _, exclusion := range executionRecordSourcePatterns {
			// A network program with a replay record runs without the network.
			if exclusion.reason == "network" && input.replayPath != "" {
				continue
			}
			if exclusion.pattern.Match(source) {
				return exclusion.reason
			}
		}
	}
	programHash, compile := harness.programHash(program)
	if programHash == "" {
		if compile.timedOut {
			return "timeout"
		}
		return "compile"
	}
	first := harness.cx("old", program, input)
	second := harness.cx("old", program, input)
	switch {
	case first.timedOut || second.timedOut:
		return "timeout"
	case executionRecordGoPanic(first) || executionRecordGoPanic(second):
		return "crash"
	case first.exitCode != second.exitCode || !bytes.Equal(first.stdout, second.stdout):
		return "varies"
	}
	sourceHash, err := executionRecordSourceHash(harness.directory(program), program)
	if err != nil {
		t.Fatal(err)
	}
	*record = executionRecord{
		programHash: programHash,
		sourceHash:  sourceHash,
		inputHash:   executionRecordInputHash(input),
		outputHash:  executionRecordHash(first.stdout),
		exitCode:    first.exitCode,
		name:        program,
	}
	record.recordHash = executionRecordRecordHash(*record)
	*stdout = first.stdout
	return ""
}

// executionRecordImageCore returns the runner of the image-core form, the
// one executionRecordsImageCoreEnv names or cx-core-image built into dir.
func executionRecordImageCore(t *testing.T, dir string) string {
	if path := os.Getenv(executionRecordsImageCoreEnv); path != "" {
		return path
	}
	path := filepath.Join(dir, "cx-core-image")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	tags := "cxcore"
	if valuetypes.PointerSizeBytes == 8 {
		tags += ",ptr64"
	}
	if out, err := exec.Command("go", "build", "-o", path, "-tags", tags, "../t4-cx-command-image").CombinedOutput(); err != nil {
		t.Fatalf("go build of cx-core-image: %v\n%s", err, out)
	}
	return path
}
