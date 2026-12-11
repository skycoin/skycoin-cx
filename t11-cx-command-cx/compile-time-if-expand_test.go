package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	"github.com/skycoin/skycoin-cx/t7-cx-runtime-libraries"
)

// sourceCompileRunOutput compiles source as main.cx for target, runs it
// and returns what it printed, or the compile errors.
func sourceCompileRunOutput(t *testing.T, target ast.CompileTarget, source string) (string, []string) {
	t.Helper()
	if problems := compileTimeIfCompile(t, target, source); problems != nil {
		return "", problems
	}
	printed := captureStdout(t, func() {
		if err := interpreter.RunCompiled(astbuild.AST, 0, nil); err != nil {
			t.Fatal(err)
		}
	})
	return printed, nil
}

// The branch #if keeps for each kind of condition, with the lines of the
// source kept, so a later compile error names its own line.
func TestFunctionalCompileTimeIfBranches(t *testing.T) {
	cases := []struct {
		name    string
		globals string
		body    string
		printed string
	}{
		{"taken", "", "#if true {\n\ti32.print(1)\n}\n", "1\n"},
		{"not taken", "", "#if false {\n\ti32.print(1)\n}\ni32.print(2)\n", "2\n"},
		{"else", "", "#if 1 > 2 { i32.print(1) } #else { i32.print(2) }\n", "2\n"},
		{"else if", "", "#if false { i32.print(1) } #else if 2 == 3-1 { i32.print(2) } #else { i32.print(3) }\n", "2\n"},
		{"const", "const N = 3\n", "#if N*2 == 6 && \"a\"+\"b\" == \"ab\" { i32.print(N) }\n", "3\n"},
		{"iota", "const (\n\tA = iota\n\tB\n)\n", "#if B == 1 { i32.print(B) }\n", "1\n"},
		{"typed", "const M ui8 = 240\n", "#if M &^ 0x30 == 192 && 1L << 3 == 8 { i32.print(4) }\n", "4\n"},
		{"nested", "", "#if true {\n#if false { i32.print(1) } #else { i32.print(2) }\n}\n", "2\n"},
		{"strings and comments", "", "#if true { printf(\"%s\\n\", \"} #else {\") } // #if x {\n", "} #else {\n"},
		{"string order", "", "#if \"b\" > \"a\" && \"a\" <= \"a\" && \"x\" != \"y\" { i32.print(5) }\n", "5\n"},
		{"version", "", "#if cx.Version >= 2612020001 && !cx.HostIndependent { i32.print(6) }\n", "6\n"},
		{"library", "", "#if cx.LibraryEnabled(\"net\") { i32.print(1) } #else { i32.print(7) }\n", "7\n"},
		{"precedence", "", "#if (true || false && false) && 1 + 2 * 3 == 7 && 1 << 2 + 1 == 5 { i32.print(9) }\n", "9\n"},
		{"arithmetic", "", "#if 7 % 4 == 3 && 7 / 2 == 3 && (6 | 1) ^ 2 == 5 && 6 & 3 == 2 && 1 << 4 >> 2 == 4 { i32.print(8) }\n", "8\n"},
	}
	for _, c := range cases {
		source := "package main\n" + c.globals + "func main() {\n" + c.body + "}\n"
		printed, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, source)
		if problems != nil || printed != c.printed {
			t.Errorf("%s: printed %q, errors %q, want %q", c.name, printed, problems, c.printed)
		}
	}

	source := "package main\nfunc main() {\n#if false {\n\ti32.print(1)\n} #else {\n\ti32.print(2)\n}\n\tvar x i32 = \"line 8\"\n\ti32.print(x)\n}\n"
	if _, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, source); len(problems) != 1 || !strings.Contains(problems[0], "main.cx:8:") {
		t.Errorf("error after #if: %q, want one at main.cx:8", problems)
	}
}

// A condition that is not constant, or a #if or #else that is not well
// formed, is refused at its place with a message that says why.
func TestFunctionalCompileTimeIfRefusals(t *testing.T) {
	cases := []struct {
		name    string
		globals string
		body    string
		want    string
	}{
		{"global", "var g i32 = 1\n", "#if g == 1 {\n}\n", "main.cx:4:5 the condition of #if is not constant: g is not a const declared outside #if"},
		{"call", "", "#if f() {\n}\n", "main.cx:3:5 the condition of #if is not constant: it calls f"},
		{"integer", "", "#if 1 {\n}\n", "main.cx:3:5 the condition of #if is not constant: it is integer, not bool"},
		{"float", "", "#if 1.5 > 1 {\n}\n", "main.cx:3:5 the condition of #if is not constant: a float 1.5 in #if, which takes integers, bools and strs"},
		{"mixed", "", "#if 1 == \"a\" {\n}\n", "main.cx:3:5 the condition of #if is not constant: integer == str"},
		{"no brace", "", "#if true\n", "main.cx:3:1 #if needs a condition and then {"},
		{"no condition", "", "#if {\n}\n", "main.cx:3:1 #if needs a condition and then {"},
		{"open", "", "", "main.cx:4:10 the { of #if is not closed"},
		{"stray else", "", "#else {\n}\n", "main.cx:3:1 #else without #if before it"},
		{"else line", "", "#if true {\n}\n#else {\n}\n", "main.cx:5:1 #else must be on the line of the } before it"},
		{"unbalanced", "", "#if true {\n\tf(]\n}\n", "main.cx:4:4 unexpected ] in the branch of #if"},
		{"library", "", "#if cx.LibraryEnabled(\"gfx\") {\n}\n", "main.cx:3:5 the condition of #if is not constant: cx.LibraryEnabled(\"gfx\") names no library"},
		{"builtin", "", "#if cx.Clock {\n}\n", "main.cx:3:5 the condition of #if is not constant: cx.Clock is not a built-in constant"},
		{"float const", "const F f64 = 2.0\n", "#if F > 1 {\n}\n", "main.cx:4:5 the condition of #if is not constant: the const F is a float"},
		{"f32 const", "const G f32 = 2.0\n", "#if G > 1 {\n}\n", "main.cx:4:5 the condition of #if is not constant: the const G is a float"},
		{"division", "", "#if 1/0 == 1 {\n}\n", "main.cx:3:5 the condition of #if is not constant: division by zero"},
	}
	for _, c := range cases {
		source := "package main\n" + c.globals + "func main() {\n" + c.body + "}\n"
		if c.name == "open" {
			source = "package main\nfunc main() {\n}\n#if true {\n"
		}
		if _, problems := sourceCompileRunOutput(t, ast.CompileTarget{}, source); len(problems) == 0 || problems[0] != "error: "+c.want {
			t.Errorf("%s: errors %q, want %q", c.name, problems, c.want)
		}
	}
}

// In a host independent compile #if reads consts, cx.Version and
// cx.HostIndependent, and no library is enabled.
func TestFunctionalCompileTimeIfHostIndependentConstants(t *testing.T) {
	source := "package main\nconst N = 2\nfunc main() {\n#if cx.HostIndependent && !cx.LibraryEnabled(\"terminal\") && N == 2 && cx.Version > 0 { i32.print(1) } #else { i32.print(2) }\n}\n"
	if printed, problems := sourceCompileRunOutput(t, ast.CompileTarget{CompileTargetHostIndependent: true}, source); problems != nil || printed != "1\n" {
		t.Errorf("host independent: printed %q, errors %q, want 1", printed, problems)
	}
}

// In a host independent compile cx.LibraryEnabled is false even for a
// library --enable names, so every host compiles the same program.
func TestFunctionalCompileTimeIfHostIndependentLibraryEnabled(t *testing.T) {
	initProgram()
	astbuild.AST = libraries.ProgramMake()
	libraries.PackagesRegister(astbuild.AST)
	astbuild.AST.CxIrState.CxIrStateCompileTarget = ast.CompileTarget{CompileTargetHostIndependent: true}
	astbuild.AST.ProgramLibrariesEnabled[opcodetable.LibraryCodeCipher] = true
	astbuild.TemporaryVariableCounter = 0
	source := "package main\nfunc main() {\n#if cx.LibraryEnabled(\"cipher\") { i32.print(1) } #else { i32.print(2) }\n}\n"
	if err := compileSourceStrings([]ast.CXSourceFilePathText{"main.cx"}, []string{source}); err != nil {
		t.Fatal(err)
	}
	printed := captureStdout(t, func() {
		if err := interpreter.RunCompiled(astbuild.AST, 0, nil); err != nil {
			t.Fatal(err)
		}
	})
	if printed != "2\n" {
		t.Errorf("printed %q, want 2", printed)
	}
}

// cx.LibraryEnabled is true when --enable names one operation of the
// library.
func TestFunctionalCompileTimeIfLibraryOperationEnabled(t *testing.T) {
	file := filepath.Join(t.TempDir(), "main.cx")
	source := "package main\nfunc main() {\n#if cx.LibraryEnabled(\"cipher\") { i32.print(1) } #else { i32.print(2) }\n}\n"
	if err := os.WriteFile(file, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		flag    string
		printed string
	}{
		{"--enable=cipher.HashStateNew", "1\n"},
		{"--enable=net", "2\n"},
	} {
		cmd := exec.Command(os.Args[0], test.flag, file)
		cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
		out, err := cmd.CombinedOutput()
		if err != nil || string(out) != test.printed {
			t.Errorf("%s: output %q, %v, want %q", test.flag, out, err, test.printed)
		}
	}
}

// A condition reads a const of its own package by its bare name and a const
// of another package as package.name, and the value of that const reads the
// consts of its own package, so two packages may declare the same name.
func TestFunctionalCompileTimeIfPackageConstants(t *testing.T) {
	initProgram()
	astbuild.AST = libraries.ProgramMake()
	libraries.PackagesRegister(astbuild.AST)
	astbuild.TemporaryVariableCounter = 0
	librarySource := "package lib\nconst N = 1\nconst M = N + 10\nfunc Zero() (zero i32) {\n\treturn 0\n}\n"
	mainSource := "package main\nimport \"lib\"\nconst N = 2\nfunc main() {\n\ti32.print(lib.Zero())\n#if lib.M == 11 && lib.N == 1 && N == 2 { i32.print(1) } #else { i32.print(2) }\n}\n"
	if err := compileSourceStrings([]ast.CXSourceFilePathText{"lib.cx", "main.cx"}, []string{librarySource, mainSource}); err != nil {
		t.Fatal(err)
	}
	printed := captureStdout(t, func() {
		if err := interpreter.RunCompiled(astbuild.AST, 0, nil); err != nil {
			t.Fatal(err)
		}
	})
	if printed != "0\n1\n" {
		t.Errorf("printed %q, want 0 and 1", printed)
	}
}
