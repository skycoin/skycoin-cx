package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
)

// cxshellTestProgram calls cxshell.Run from CX and prints what it returns.
const cxshellTestProgram = `package main
import "sys/cxshell"
import "sys/string"
func main() {
	var code i32
	var out str
	var errText str
	code, out, errText = cxshell.Run("mkdir -p a/b; printf 'x\ny\nx\n' > a/b/f; sort a/b/f | uniq -c; find . -type f; curl host")
	string.PrintLine(out)
	string.PrintLine(errText)
	i32.print(code)
}
`

// cxshellTestRun runs cx with args and returns its exit code and output.
func cxshellTestRun(t *testing.T, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	cmd.Stdin = strings.NewReader("")
	out, err := cmd.CombinedOutput()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(out)
}

// TestIntegrationCxshellBackingsDeterministic runs cx shell and a CX program that
// calls cxshell.Run on the OS backing and the ram disk, decision D172.
func TestIntegrationCxshellBackingsDeterministic(t *testing.T) {
	program := filepath.Join(t.TempDir(), "cxshell.cx")
	if err := os.WriteFile(program, []byte(cxshellTestProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	script := "mkdir -p src; for n in 3 1 2; do echo line$n >> src/f; done; sort -r src/f | head -n 2; find . | sort; ls -l src; echo $(cat src/f | wc -l)"
	runs := map[string]func(flags ...string) []string{
		"cx shell": func(flags ...string) []string { return append(append([]string{"shell"}, flags...), "-c", script) },
		"program":  func(flags ...string) []string { return append(append([]string{"--enable=cxshell"}, flags...), program) },
	}
	wants := map[string]string{
		"cx shell": "line3\nline2\n.\n./src\n./src/f\n-rw-r--r--\tcx\tcx\t18\tJan  1 00:00\tf\n3\n",
		"program":  "      2 x\n      1 y\n./a/b/f\n\ncxshell: curl: not available in cxshell, it runs no host programs and has no network\n\n127\n",
	}
	for name, arguments := range runs {
		for _, backing := range []sandbox.FileSystemBackingName{sandbox.FileSystemBackingOs, sandbox.FileSystemBackingMemory} {
			code, out := cxshellTestRun(t, arguments("--file-system="+string(backing), "--sandbox", t.TempDir())...)
			if code != 0 || out != wants[name] {
				t.Errorf("%s on %s: exit %d and\n%q\nwant exit 0 and\n%q", name, backing, code, out, wants[name])
			}
		}
	}
}

// TestIntegrationCxshellRefusedWhereNotDeterministic checks that a program needs
// --enable=cxshell and that cx build, which links no shell, refuses it.
func TestIntegrationCxshellRefusedWhereNotDeterministic(t *testing.T) {
	program := filepath.Join(t.TempDir(), "cxshell.cx")
	if err := os.WriteFile(program, []byte(cxshellTestProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := cxshellTestRun(t, "--file-system=memory", program); code == 0 || !strings.Contains(out, "library cxshell is not enabled") {
		t.Errorf("without --enable=cxshell: exit %d, %q", code, out)
	}
	if code, out := cxshellTestRun(t, "build", "-o", filepath.Join(t.TempDir(), "built"), program); code == 0 || !strings.Contains(out, "cxshell library") {
		t.Errorf("cx build: exit %d, %q", code, out)
	}
}
