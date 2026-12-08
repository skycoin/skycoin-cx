package cx

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// sourceFileNamesTestSources are the files of a program whose function in
// c.cx divides by zero. The others fail to compile: wrong.cx, import.cx and
// syntax.cx in one place, twice.cx by declaring helper of b.cx again.
var sourceFileNamesTestSources = map[string]string{
	"main.cx":   "package main\n\n\n\nfunc main() {\n\ti32.print(helper(6))\n\ti32.print(divide(1))\n}\n",
	"b.cx":      "package main\n\nfunc helper(x i32) (y i32) {\n\ty = x * 7\n}\n",
	"c.cx":      "package main\n\n\nfunc divide(x i32) (y i32) {\n\tvar zero i32\n\ty = x / zero\n}\n",
	"wrong.cx":  "package main\n\nfunc divide(x i32) (y i32) {\n\ty = x / undefinedName\n}\n",
	"import.cx": "package main\n\nimport \"nosuchpackage\"\n",
	"syntax.cx": "package main\n\nfunc f() {\n\tvar x i32 = )\n}\n",
	"twice.cx":  "package main\n\n\nfunc helper(z i32) (w i32) {\n\tw = z\n}\n",
	"fields.cx": "package main\n\ntype T struct {\n\ta i32\n\ta i32\n}\n",
}

// sourceFileNamesRun writes sourceFileNamesTestSources into dir, runs cx with
// arguments there and returns what it printed and whether it succeeded.
func sourceFileNamesRun(t *testing.T, dir string, arguments ...string) (string, bool) {
	t.Helper()
	for name, source := range sourceFileNamesTestSources {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command(os.Args[0], arguments...)
	command.Dir = dir
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	var exitError *exec.ExitError
	if err != nil && !errors.As(err, &exitError) {
		t.Fatalf("cx %s: %v\n%s", strings.Join(arguments, " "), err, output)
	}
	return string(output), err == nil
}

// A compile error, a runtime error and its call stack name the file and line
// they happen in, whichever of several files that is and in whatever order
// the files are given. A compile error that is the whole output has no
// second error. A built image holds each file name once.
func TestIntegrationSourceFileNames(t *testing.T) {
	runtimeError := "42\nerror: c.cx:6, CX_RUNTIME_ERROR, runtime error: integer divide by zero\n"
	runs := []struct {
		names  []string
		want   []string
		output string
	}{
		{[]string{"main.cx", "b.cx", "c.cx"}, []string{runtimeError, "ProgramInput\n\tc.cx:4 : divide() : 1\n"}, ""},
		{[]string{"c.cx", "b.cx", "main.cx"}, []string{runtimeError, "ProgramInput\n\tc.cx:4 : divide() : 1\n"}, ""},
		{[]string{"main.cx", "wrong.cx", "b.cx"}, []string{"error: wrong.cx:4:10 identifier 'undefinedName' does not exist\n"}, ""},
		{[]string{"b.cx", "main.cx", "wrong.cx"}, []string{"error: wrong.cx:4:10 identifier 'undefinedName' does not exist\n"}, ""},
		{[]string{"main.cx", "import.cx", "b.cx", "c.cx"}, []string{"error: import.cx:3:8 could not import nosuchpackage"}, ""},
		{[]string{"main.cx", "b.cx", "c.cx", "twice.cx"}, nil, "error: twice.cx:4:6 'helper' redeclared in this block, other declaration at b.cx:3:6\n"},
		{[]string{"main.cx", "syntax.cx", "b.cx"}, nil, "error: syntax.cx:4:14 syntax error: unexpected )\n"},
		{[]string{"main.cx", "b.cx", "c.cx", "fields.cx"}, nil, "error: fields.cx:5:2 Multiply defined struct field: a\n"},
	}
	for _, run := range runs {
		output, succeeded := sourceFileNamesRun(t, t.TempDir(), run.names...)
		if run.output != "" && output != run.output {
			t.Errorf("cx %s printed\n%s\nwant only\n%s", strings.Join(run.names, " "), output, run.output)
		}
		for _, want := range run.want {
			if succeeded || !strings.Contains(output, want) {
				t.Errorf("cx %s printed\n%s\nwant a failure that holds\n%s", strings.Join(run.names, " "), output, want)
			}
		}
	}

	dir := t.TempDir()
	if output, succeeded := sourceFileNamesRun(t, dir, "build", "--target=image", "-o", "program.cximage", "main.cx", "b.cx", "c.cx"); !succeeded {
		t.Fatalf("cx build --target=image: %s", output)
	}
	file, err := os.ReadFile(filepath.Join(dir, "program.cximage"))
	if err != nil {
		t.Fatal(err)
	}
	image, problem := ir.ImageFileDecode(file)
	if problem != ir.ImageFileProblemNone {
		t.Fatal(ir.ImageFileProblemMessages[problem])
	}
	var fileNames []string
	for _, fileName := range image.ImageFileNames {
		fileNames = append(fileNames, string(fileName))
	}
	slices.Sort(fileNames)
	if want := []string{"b.cx", "c.cx", "main.cx"}; !slices.Equal(fileNames, want) {
		t.Errorf("the image holds the file names %q, want %q", fileNames, want)
	}
}
