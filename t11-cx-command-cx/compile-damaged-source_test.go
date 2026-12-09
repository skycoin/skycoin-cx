package cx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// compileDamagedEnv names the source file a child of TestIntegrationCompileDamagedSource
// compiles. CX_COMPILE_DAMAGED_COUNT sets the number of damaged sources,
// CX_COMPILE_DAMAGED_SEED the seed and CX_COMPILE_DAMAGED_KEEP a directory
// that keeps the sources that crash the compiler.
const compileDamagedEnv = "CX_COMPILE_DAMAGED_CHILD"

// compileDamagedTokens are inserted into a source to damage it.
var compileDamagedTokens = []string{
	"{", "}", "(", ")", "[", "]", ",", ";", ":", ":=", "=", "*", "&", ".", "...",
	"+", "-", "<", ">", "==", "!", "++", "&&", "\n", "func", "var", "type",
	"struct", "return", "if", "else", "for", "package", "import", "goto", "break",
	"continue", "case", "switch", "0", "1.5", "\"s\"", "'a'", "x", "main", "i32",
	"str", "[]i32", "*i32", "[3]i32", "f()", "x.y", "a[0]", "len", "nil", "true",
	"new", "&x", "*x", "x[1:2]", "go", "aff", "global", "0x1F", "-1", "u8", "f64",
}

// compileDamagedChild compiles the file of compileDamagedEnv and exits with
// the exit code of cx, outside the test framework.
func compileDamagedChild(path string) {
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(valuetypes.CXInternalError)
	}
	initProgram()
	if err := compileSourceStrings([]ast.CXSourceFilePathText{ast.CXSourceFilePathText(filepath.Base(path))}, []string{string(source)}); err != nil {
		os.Exit(valuetypes.CXCompilationError)
	}
	os.Exit(valuetypes.CXSuccess)
}

// compileDamagedSeeds returns the CX sources of tests/, examples included.
func compileDamagedSeeds(t *testing.T) [][]byte {
	var seeds [][]byte
	tests := os.DirFS(filepath.Join("..", "tests"))
	err := fs.WalkDir(tests, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "deprecated" {
			return fs.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".cx") {
			return nil
		}
		source, err := fs.ReadFile(tests, path)
		if err != nil {
			return err
		}
		seeds = append(seeds, source)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return seeds
}

// compileDamagedMutate damages source with one to three random edits.
func compileDamagedMutate(random *rand.Rand, source []byte) []byte {
	damaged := append([]byte(nil), source...)
	for edits := 1 + random.Intn(3); edits > 0; edits-- {
		if len(damaged) == 0 {
			damaged = []byte(compileDamagedTokens[random.Intn(len(compileDamagedTokens))])
			continue
		}
		position := random.Intn(len(damaged))
		length := 1 + random.Intn(16)
		if position+length > len(damaged) {
			length = len(damaged) - position
		}
		switch random.Intn(8) {
		case 5, 6, 7:
			// A word replaced by a token keeps the syntax more often, so the
			// damage reaches the passes after the parser.
			start, end := compileDamagedWord(damaged, position)
			token := compileDamagedTokens[random.Intn(len(compileDamagedTokens))]
			damaged = append(damaged[:start:start], append([]byte(token), damaged[end:]...)...)
		case 0:
			damaged = append(damaged[:position:position], damaged[position+length:]...)
		case 1:
			token := " " + compileDamagedTokens[random.Intn(len(compileDamagedTokens))] + " "
			damaged = append(damaged[:position:position], append([]byte(token), damaged[position:]...)...)
		case 2:
			chunk := append([]byte(nil), damaged[position:position+length]...)
			target := random.Intn(len(damaged))
			damaged = append(damaged[:target:target], append(chunk, damaged[target:]...)...)
		case 3:
			damaged = damaged[:position]
		default:
			damaged[position] = byte(32 + random.Intn(95))
		}
	}
	return damaged
}

// compileDamagedWord returns the bounds of the word or the symbol at position.
func compileDamagedWord(source []byte, position int) (int, int) {
	wordByte := func(b byte) bool {
		return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	if !wordByte(source[position]) {
		return position, position + 1
	}
	start, end := position, position
	for start > 0 && wordByte(source[start-1]) {
		start--
	}
	for end < len(source) && wordByte(source[end]) {
		end++
	}
	return start, end
}

// compileDamagedCases are sources that crashed the compiler before they
// became compile errors.
var compileDamagedCases = []string{
	"package main\nimport \"m\nfunc main() {}\n",
	"package  0 main\n\ntype T struct {\n\ta i32\n}\n\nfunc main() {}\n",
	"package[main\nvar x i32 = 1\nfunc main() {}\n",
	"package main\nfunc main() {\n" + strings.Repeat("{", 260) + "i32.print(1)\n" + strings.Repeat("}", 260) + "\n}\n",
	"package main\nfunc f() {}\nfunc main() {\n\tvar x i32\n\tx = f().y\n}\n",
	"package main\nfunc main() {\n\tassert(1)\n}\n",
	"package main\nfunc f() {}\nfunc main() {\n\tf()++\n}\n",
}

// TestIntegrationCompileDamagedCases compiles compileDamagedCases in child processes.
// Each must end with a compile error that names its file and line.
func TestIntegrationCompileDamagedCases(t *testing.T) {
	directory := t.TempDir()
	for index, source := range compileDamagedCases {
		path := filepath.Join(directory, "case"+strconv.Itoa(index)+".cx")
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
		reason, output := compileDamagedRun(path)
		if reason != "" {
			t.Errorf("case %d: %s\n%s", index, reason, output)
			continue
		}
		if !bytes.Contains(output, []byte("error: case"+strconv.Itoa(index)+".cx:")) {
			t.Errorf("case %d: no compile error with a file and line:\n%s", index, output)
		}
	}
}

// TestIntegrationCompileDamagedSource compiles randomly damaged copies of the sources of
// tests/ in child processes. Each must compile or end with a compile error,
// never with a Go panic or a failed assert.
func TestIntegrationCompileDamagedSource(t *testing.T) {
	count := 300
	if testing.Short() {
		count = 60
	}
	count = compileDamagedEnvInt(t, "CX_COMPILE_DAMAGED_COUNT", count)
	seed := int64(compileDamagedEnvInt(t, "CX_COMPILE_DAMAGED_SEED", 1))
	keep := os.Getenv("CX_COMPILE_DAMAGED_KEEP")
	seeds := compileDamagedSeeds(t)
	random := rand.New(rand.NewSource(seed))
	directory := t.TempDir()
	sources := make([]string, count)
	for index := range sources {
		sources[index] = filepath.Join(directory, strconv.Itoa(index)+".cx")
		if err := os.WriteFile(sources[index], compileDamagedMutate(random, seeds[random.Intn(len(seeds))]), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var lock sync.Mutex
	failures := map[string]int{}
	work := make(chan string)
	var group sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for path := range work {
				reason, output := compileDamagedRun(path)
				if reason == "" {
					continue
				}
				lock.Lock()
				failures[reason]++
				if failures[reason] == 1 {
					t.Errorf("%s: %s\n%s", path, reason, output)
				}
				if keep != "" {
					compileDamagedKeep(t, path, keep)
				}
				lock.Unlock()
			}
		}()
	}
	for _, path := range sources {
		work <- path
	}
	close(work)
	group.Wait()
	reasons := make([]string, 0, len(failures))
	for reason, times := range failures {
		reasons = append(reasons, fmt.Sprintf("%5d %s", times, reason))
	}
	sort.Strings(reasons)
	if len(reasons) > 0 {
		t.Logf("%d damaged sources, crashes by place:\n%s", count, strings.Join(reasons, "\n"))
	}
}

// compileDamagedEnvInt returns the integer of the environment variable name,
// fallback when it is not set.
func compileDamagedEnvInt(t *testing.T, name string, fallback int) int {
	text := os.Getenv(name)
	if text == "" {
		return fallback
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return value
}

// compileDamagedKeep copies the source at path into the directory keep.
func compileDamagedKeep(t *testing.T, path string, keep string) {
	source, err := os.ReadFile(path)
	if err == nil {
		err = os.WriteFile(filepath.Join(keep, filepath.Base(path)), source, 0o600)
	}
	if err != nil {
		t.Error(err)
	}
}

// compileDamagedRun compiles path in a child and returns why it crashed, ""
// when it compiled or ended with a compile error.
func compileDamagedRun(path string) (string, []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	child.Env = append(os.Environ(), compileDamagedEnv+"="+path)
	output, err := child.CombinedOutput()
	if ctx.Err() != nil {
		return "compile timed out", output
	}
	var exitError *exec.ExitError
	if err != nil && !errors.As(err, &exitError) {
		return "child did not run: " + err.Error(), output
	}
	code := child.ProcessState.ExitCode()
	if code == valuetypes.CXSuccess || code == valuetypes.CXCompilationError {
		if !bytes.Contains(output, []byte("panic:")) && !bytes.Contains(output, []byte("assert failed")) {
			return "", output
		}
	}
	return "exit " + strconv.Itoa(code) + " at " + compileDamagedCrashPlace(output), output
}

// compileDamagedCrashPlace returns the first frame of a skycoin-cx package in
// the crash output, the place that crashed.
func compileDamagedCrashPlace(output []byte) string {
	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "assert failed") {
			if at := strings.Index(line, " at "); at >= 0 {
				return strings.Fields(line[at+4:])[0]
			}
		}
	}
	lines := strings.Split(string(output), "\n")
	for index, line := range lines {
		if strings.Contains(line, "skycoin-cx/t") && !strings.Contains(line, "panic(") && index+1 < len(lines) {
			frame := strings.TrimSpace(lines[index+1])
			if at := strings.LastIndex(frame, "/t"); at >= 0 {
				frame = frame[at+1:]
			}
			if plus := strings.Index(frame, " +"); plus >= 0 {
				frame = frame[:plus]
			}
			return frame
		}
	}
	return "unknown"
}
