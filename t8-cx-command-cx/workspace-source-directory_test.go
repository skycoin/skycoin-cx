package cx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// workspaceImportWrite writes a workspace at root whose package greeting
// prints text, and returns root.
func workspaceImportWrite(t *testing.T, root string, text string) string {
	t.Helper()
	directory := filepath.Join(root, "src", "greeting")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	source := "package greeting\n\nfunc Print() {\n\tprintf(\"" + text + "\\n\")\n}\n"
	if err := os.WriteFile(filepath.Join(directory, "greeting.cx"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// Imports resolve under --cxpath, else CXPATH, else cx in the home
// directory, and without any of them cx says so and still runs.
func TestFunctionalWorkspaceSourceDirectoryImports(t *testing.T) {
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	flagWorkspace := workspaceImportWrite(t, t.TempDir(), "from the flag")
	environmentWorkspace := workspaceImportWrite(t, t.TempDir(), "from CXPATH")
	home := t.TempDir()
	workspaceImportWrite(t, filepath.Join(home, "cx"), "from the home directory")

	directory := t.TempDir()
	importing := "package main\n\nimport \"greeting\"\n\nfunc main() {\n\tgreeting.Print()\n}\n"
	if err := os.WriteFile(filepath.Join(directory, "importing.cx"), []byte(importing), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "plain.cx"), []byte("package main\n\nfunc main() {\n\ti32.print(7)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name        string
		environment []string
		arguments   []string
		stdout      string
		stderr      string
	}{
		{"flag before CXPATH", []string{"CXPATH=" + environmentWorkspace, "HOME=" + home}, []string{"--cxpath", flagWorkspace, "importing.cx"}, "from the flag\n", ""},
		{"CXPATH before home", []string{"CXPATH=" + environmentWorkspace, "HOME=" + home}, []string{"importing.cx"}, "from CXPATH\n", ""},
		{"home", []string{"CXPATH=", "HOME=" + home, "USERPROFILE=" + home}, []string{"importing.cx"}, "from the home directory\n", ""},
		{"no home", []string{"CXPATH=", "HOME=", "USERPROFILE=", "home="}, []string{"plain.cx"}, "7\n", "cx: CXPATH is not set and there is no home directory"},
	}
	for _, c := range cases {
		run := executionRecordProcess(t, executable, append([]string{"CX_TEST_RUN_MAIN=1"}, c.environment...), directory, "", c.arguments...)
		if run.exitCode != 0 || string(run.stdout) != c.stdout {
			t.Errorf("%s: exit code %d stdout %q, want 0 %q\nstderr %s", c.name, run.exitCode, run.stdout, c.stdout, run.stderr)
		}
		if c.stderr != "" && !strings.Contains(string(run.stderr), c.stderr) {
			t.Errorf("%s: stderr %q lacks %q", c.name, run.stderr, c.stderr)
		}
	}
}
