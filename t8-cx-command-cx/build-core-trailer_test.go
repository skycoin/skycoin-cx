package cx

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

const buildCoreTrailerArgumentsSource = `package main

import "sys/os"

func main() { global os.Args
	for i := 0; i < len(os.Args); i++ {
		printf("%s\n", os.Args[i])
	}
}
`

// buildCoreTrailerProgram builds a program that prints its arguments on a
// core of its own and returns the core and the built program.
func buildCoreTrailerProgram(t *testing.T) (corePath string, builtPath string) {
	t.Helper()
	dir := t.TempDir()
	corePath = buildTestCore(t, dir)
	source := filepath.Join(dir, "arguments.cx")
	if err := os.WriteFile(source, []byte(buildCoreTrailerArgumentsSource), 0o644); err != nil {
		t.Fatal(err)
	}
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	builtPath = filepath.Join(dir, "arguments")
	if runtime.GOOS == "windows" {
		builtPath += ".exe"
	}
	build, stderr := buildTestProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, dir, buildCommand, source, "-o", builtPath, "--core", corePath)
	if build.exitCode != valuetypes.CXSuccess {
		t.Fatalf("cx build: exit code %d, stderr %q", build.exitCode, stderr)
	}
	return corePath, builtPath
}

// A built program whose trailer gives another offset, length or format, or
// that has bytes before it, fails with a message instead of running.
func TestIntegrationBuildCoreTrailerDamaged(t *testing.T) {
	corePath, builtPath := buildCoreTrailerProgram(t)
	good, err := os.ReadFile(builtPath)
	if err != nil {
		t.Fatal(err)
	}
	tail := len(good) - programrun.TrailerSizeBytes
	cases := []struct {
		name   string
		damage func([]byte) []byte
		want   string
	}{
		{"offset", func(b []byte) []byte { b[tail]++; return b }, "does not end at the trailer"},
		{"length", func(b []byte) []byte { b[tail+8]++; return b }, "does not end at the trailer"},
		{"format", func(b []byte) []byte { b[tail+20]++; return b }, "trailer format"},
		{"prefixed", func(b []byte) []byte { return append([]byte("x"), b...) }, "does not end at the trailer"},
	}
	dir := filepath.Dir(builtPath)
	for _, c := range cases {
		damaged := filepath.Join(dir, "damaged-"+c.name+filepath.Ext(builtPath))
		if err := os.WriteFile(damaged, c.damage(append([]byte(nil), good...)), 0o755); err != nil {
			t.Fatal(err)
		}
		// Bytes before the program also move the start of the core, which
		// then does not run, so a core reads that file with --program.
		executable, arguments := damaged, []string(nil)
		if c.name == "prefixed" {
			executable, arguments = corePath, []string{"--program", damaged}
		}
		run, stderr := buildTestProcess(t, executable, nil, dir, arguments...)
		if run.exitCode != valuetypes.CXCompilationError || !bytes.Contains(stderr, []byte(c.want)) {
			t.Errorf("%s: exit code %d, stderr %q, want %d and %q", c.name, run.exitCode, stderr, valuetypes.CXCompilationError, c.want)
		}
	}
}

// A core with no program appended runs the program of a built file named
// with --program and passes it the arguments after the file, and refuses
// a file with no program.
func TestIntegrationBuildCoreProgramFile(t *testing.T) {
	corePath, builtPath := buildCoreTrailerProgram(t)
	dir := filepath.Dir(builtPath)
	run, stderr := buildTestProcess(t, corePath, nil, dir, "--program", builtPath, "first", "second")
	if run.exitCode != valuetypes.CXSuccess || string(run.stdout) != "first\nsecond\n" {
		t.Errorf("--program built file: exit code %d, stdout %q, stderr %q", run.exitCode, run.stdout, stderr)
	}
	plain := filepath.Join(dir, "plain")
	if err := os.WriteFile(plain, []byte("no trailer"), 0o644); err != nil {
		t.Fatal(err)
	}
	run, stderr = buildTestProcess(t, corePath, nil, dir, "--program", plain)
	if run.exitCode != valuetypes.CXCompilationError || !bytes.Contains(stderr, []byte("holds no CX program")) {
		t.Errorf("--program plain file: exit code %d, stderr %q", run.exitCode, stderr)
	}
}

// A built program that calls an opcode number no table row has, as a
// program of a later cx can, is refused by the core, which names the
// opcode by its number.
func TestIntegrationBuildCoreOpcodeUnknown(t *testing.T) {
	dir := t.TempDir()
	corePath := buildTestCore(t, dir)
	coreBinary, err := os.ReadFile(corePath)
	if err != nil {
		t.Fatal(err)
	}
	if problems := compileTimeIfCompile(t, ast.CompileTarget{}, "package main\nfunc main() {\n\ti32.print(1)\n}\n"); problems != nil {
		t.Fatalf("compile errors: %q", problems)
	}
	changed := false
	for index := 0; index < astbuild.AST.CXProgramFunctionSlotCount(); index++ {
		if fn := astbuild.AST.CXProgramFunctionSlotLive(index); fn != nil && fn.Opcode != 0 {
			fn.Opcode = 1 << 30
			changed = true
		}
	}
	if !changed {
		t.Fatal("the program calls no opcode")
	}
	program, err := ast.CXProgramSerialize(astbuild.AST, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	built := filepath.Join(dir, "unknown")
	if runtime.GOOS == "windows" {
		built += ".exe"
	}
	if err := os.WriteFile(built, programrun.TrailerAppend(coreBinary, program), 0o755); err != nil {
		t.Fatal(err)
	}
	run, stderr := buildTestProcess(t, built, nil, dir)
	if run.exitCode != valuetypes.CXCompilationError || !bytes.Contains(stderr, []byte("opcodes this core does not include: opcode 1073741824")) {
		t.Errorf("exit code %d, stderr %q", run.exitCode, stderr)
	}
}
