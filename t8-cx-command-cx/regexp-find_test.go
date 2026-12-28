package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
)

// Compile and Find in a loop leave the program the size it was, as they
// once added an argument on every call (#120).
func TestFunctionalRegexpFindLoopProgramSize(t *testing.T) {
	source := "package main\nimport \"sys/regexp\"\nfunc main() {\n\tvar r regexp.Regexp\n\tvar e str\n\tvar s str\n\tfor i := 0; i < 100; i++ {\n\t\tr, e = regexp.Compile(\"b+\")\n\t\ts = r.Find(\"abbbc\")\n\t}\n\tprintf(\"%s %s\\n\", s, e)\n}\n"
	if problems := compileTimeIfCompile(t, ast.CompileTarget{}, source); problems != nil {
		t.Fatalf("compile errors: %q", problems)
	}
	before := astbuild.AST.CxIrState.CXArgumentMng.CXArgumentLen()
	printed := captureStdout(t, func() {
		if err := interpreter.RunCompiled(astbuild.AST, 0, nil); err != nil {
			t.Fatal(err)
		}
	})
	if after := astbuild.AST.CxIrState.CXArgumentMng.CXArgumentLen(); printed != "bbb \n" || after != before {
		t.Errorf("printed %q, arguments %d before and %d after, want bbb and no change", printed, before, after)
	}
}

// Find on a Regexp whose expression did not compile is a runtime error that
// names the expression, not a Go nil dereference (#120).
func TestFunctionalRegexpFindFailedCompile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "main.cx")
	source := "package main\nimport \"sys/regexp\"\nfunc main() {\n\tvar r regexp.Regexp\n\tvar e str\n\tr, e = regexp.Compile(\"a(\")\n\tprintf(\"%s\\n\", e)\n\tvar s str\n\ts = r.Find(\"abc\")\n}\n"
	if err := os.WriteFile(file, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], file)
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		t.Fatal(err)
	}
	exitCode := cmd.ProcessState.ExitCode()
	if exitCode != valuetypes.CXRuntimeError || !strings.HasPrefix(string(out), "error parsing regexp: missing closing ): `a(`\n") || !strings.HasPrefix(stderr.String(), "regexp: Find on a Regexp that did not compile: a(\n") {
		t.Errorf("exit code %d, stdout %q, stderr %q", exitCode, out, stderr.String())
	}
}
