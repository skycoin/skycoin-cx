package cx

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// sourceFilePathFilesWrite writes files, keyed by their slash separated path
// below dir, creating the directories they need.
func sourceFilePathFilesWrite(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for pathText, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(pathText))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// sourceFilePathRun runs cx with arguments in dir and environment added to
// that of the test. It returns what cx printed and whether it succeeded.
func sourceFilePathRun(t *testing.T, dir string, environment []string, arguments ...string) (string, bool) {
	t.Helper()
	command := exec.Command(os.Args[0], arguments...)
	command.Dir = dir
	command.Env = append(append(os.Environ(), "CX_TEST_RUN_MAIN=1"), environment...)
	output, err := command.CombinedOutput()
	var exitError *exec.ExitError
	if err != nil && !errors.As(err, &exitError) {
		t.Fatalf("cx %s: %v\n%s", strings.Join(arguments, " "), err, output)
	}
	return string(output), err == nil
}

// A source file path, given on the command line, found in a directory tree
// or in the directory of an import, is refused when it holds a byte that is
// not printable ASCII. A file that is not .cx is skipped before its name is
// checked. An import directory longer than 255 bytes is refused before it
// is read, an error in an imported file names that file, and with no
// workspace imports resolve under /src.
func TestIntegrationSourceFilePathAscii(t *testing.T) {
	const mainSource = "package main\n\nfunc main() {\n\ti32.print(1234567)\n}\n"
	const librarySource = "package library\n\nfunc Answer() (answer i32) {\n\tanswer = 42\n}\n"
	importSource := func(packageName string) string {
		return "package main\n\nimport \"" + packageName + "\"\n\nfunc main() {\n\ti32.print(" + packageName + ".Answer())\n}\n"
	}
	dir := t.TempDir()
	longPackage := strings.Repeat("p", 60)
	// The workspace and its src directory are under 255 bytes, and the
	// import directory of longPackage below them is over.
	workspace := filepath.Join(dir, strings.Repeat("w", max(1, 200-len(dir)-1)))
	sourceFilePathFilesWrite(t, dir, map[string]string{
		"caf\u00e9.cx":                  mainSource,
		"tree/main.cx":                  mainSource,
		"tree/sub/\u00e9t\u00e9.cx":     "package main\n",
		"plain/main.cx":                 mainSource,
		"plain/notes \u00e9.txt":        "not a source file",
		"good.cx":                       importSource("library"),
		"bad.cx":                        importSource("refused"),
		"long.cx":                       importSource(longPackage),
		"src/library/library.cx":        librarySource,
		"library/library.cx":            librarySource,
		"two.cx":                        importSource("twofiles"),
		"src/twofiles/a.cx":             strings.Replace(librarySource, "library", "twofiles", 1),
		"src/twofiles/b.cx":             "package twofiles\n\nfunc Broken() {\n\tvar broken i32 = undefinedName\n}\n",
		"src/library/notes \u00e9.md":   "not a source file",
		"src/refused/library.cx":        strings.Replace(librarySource, "library", "refused", 1),
		"src/refused/d\u00e9j\u00e0.cx": "package refused\n",
	})
	sourceFilePathFilesWrite(t, workspace, map[string]string{
		"src/" + longPackage + "/library.cx": strings.Replace(librarySource, "library", longPackage, 1),
	})
	if len(filepath.Join(workspace, "src", longPackage)) <= 255 || len(filepath.Join(workspace, "src")) > 255 {
		t.Fatalf("workspace of %d bytes does not put the import directory over 255 bytes", len(workspace))
	}
	treeFile := filepath.Join("tree", "sub", "\u00e9t\u00e9.cx")

	refusals := []struct {
		environment []string
		arguments   []string
		wants       []string
	}{
		{nil, []string{"caf\u00e9.cx"}, []string{"caf\u00e9.cx: source file path: path \"caf\u00e9.cx\" holds byte 0xc3 at offset 3"}},
		{nil, []string{"tree"}, []string{treeFile + ": source file path: path " + strconv.Quote(treeFile) + " holds byte 0xc3 at offset " + strconv.Itoa(strings.IndexByte(treeFile, 0xc3))}},
		{nil, []string{"--cxpath", dir, "bad.cx"}, []string{"refused", "d\u00e9j\u00e0.cx\" holds byte 0xc3 at offset"}},
		{nil, []string{"--cxpath", workspace, "long.cx"}, []string{longPackage, "longer than 255"}},
		// An error in the second file of an import names that file.
		{nil, []string{"--cxpath", dir, "two.cx"}, []string{"src/twofiles/b.cx:4"}},
		// With no workspace, as when CXPATH is refused, imports resolve under /src
		// and never under the working directory.
		{[]string{"CXPATH=" + filepath.Join(dir, "caf\u00e9")}, []string{"good.cx"}, []string{"0xc3", "library: source file or library not found"}},
	}
	for _, refusal := range refusals {
		output, succeeded := sourceFilePathRun(t, dir, refusal.environment, refusal.arguments...)
		missing := succeeded || strings.Contains(output, "1234567")
		for _, want := range refusal.wants {
			missing = missing || !strings.Contains(output, want)
		}
		if missing {
			t.Errorf("cx %s succeeded %v, printed\n%s\nwant a failure naming %q", strings.Join(refusal.arguments, " "), succeeded, output, refusal.wants)
		}
	}
	for _, run := range []struct {
		arguments []string
		want      string
	}{
		{[]string{"plain"}, "1234567"},
		{[]string{"--cxpath", dir, "good.cx"}, "42"},
	} {
		output, succeeded := sourceFilePathRun(t, dir, nil, run.arguments...)
		if !succeeded || !strings.Contains(output, run.want) {
			t.Errorf("cx %s succeeded %v, printed\n%s\nwant %s", strings.Join(run.arguments, " "), succeeded, output, run.want)
		}
	}
}

// cx --lexer prints the tokens of the first source file under the path it
// was given, and says that it ignores the others.
func TestIntegrationSourceFileLexerName(t *testing.T) {
	dir := t.TempDir()
	const source = "package main\n\nfunc main() {\n\ti32.print(7)\n}\n"
	sourceFilePathFilesWrite(t, dir, map[string]string{"sub/first.cx": source, "second.cx": "package main\n"})
	first := filepath.Join("sub", "first.cx")
	output, succeeded := sourceFilePathRun(t, dir, nil, "--lexer=true", first, "second.cx")
	if !succeeded || !strings.Contains(output, "#file: "+first+", line: ") || strings.Contains(output, "#file: second.cx") || !strings.Contains(output, "Ignoring all except "+first) {
		t.Errorf("cx --lexer succeeded %v, printed\n%s\nwant the tokens of %s", succeeded, output, first)
	}
}

// cx chain names each file of a program by its path below the directory
// that holds them all, and an error names the file it is in.
func TestIntegrationSourceFileChainNames(t *testing.T) {
	dir := t.TempDir()
	sourceFilePathFilesWrite(t, dir, map[string]string{
		"bank/main.cx":          "package main\n\nfunc main() {\n\tvar broken i32 = undefinedMain\n}\n",
		"bank/ledger/ledger.cx": "package ledger\n\nfunc Broken() {\n\tvar broken i32 = undefinedName\n}\n",
	})
	spec, succeeded := sourceFilePathRun(t, dir, nil, "chain", "spec")
	if !succeeded {
		t.Fatalf("cx chain spec failed:\n%s", spec)
	}
	sourceFilePathFilesWrite(t, dir, map[string]string{"chain.spec": spec})
	output, succeeded := sourceFilePathRun(t, dir, nil, "chain", "genesis", "--spec", "chain.spec", filepath.Join("bank", "main.cx"), filepath.Join("bank", "ledger", "ledger.cx"))
	if succeeded || !strings.Contains(output, "ledger/ledger.cx:4") || !strings.Contains(output, "error: main.cx:4") {
		t.Errorf("cx chain genesis succeeded %v, printed\n%s\nwant an error in ledger/ledger.cx:4 and main.cx:4", succeeded, output)
	}
}
