package hostpath

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// pathRefusalCodeOf returns the code of the PathRefusal in err, or 0.
func pathRefusalCodeOf(err error) PathRefusalCode {
	var refusal *PathRefusal
	if errors.As(err, &refusal) {
		return refusal.PathRefusalCode
	}
	return 0
}

// Every constructor refuses an empty path, a NUL byte and a path longer
// than PathLengthMaximum, and accepts one of exactly that length.
func TestFunctionalHostPathConstructorsRefuse(t *testing.T) {
	constructors := []struct {
		constructorName string
		construct       func(string) error
	}{
		{"PathNew", func(pathText string) error { _, err := PathNew(pathText); return err }},
		{"DatabaseFileNew", func(pathText string) error { _, err := DatabaseFileNew(pathText); return err }},
		{"ProfileFileNew", func(pathText string) error { _, err := ProfileFileNew(pathText); return err }},
		{"BuiltProgramFileNew", func(pathText string) error { _, err := BuiltProgramFileNew(pathText); return err }},
		{"OutputDirectoryNew", func(pathText string) error { _, err := OutputDirectoryNew(pathText); return err }},
		{"SandboxRootNew", func(pathText string) error { _, err := SandboxRootNew(pathText); return err }},
		{"PathElementNameNew", func(pathText string) error { _, err := PathElementNameNew(pathText); return err }},
	}
	cases := []struct {
		caseName  string
		pathText  string
		wantCode  PathRefusalCode
		emptyOkay bool
	}{
		{"empty", "", PathRefusalCodeEmpty, true},
		{"NUL byte", "a\x00b", PathRefusalCodeNul, false},
		{"over length", strings.Repeat("a", PathLengthMaximum+1), PathRefusalCodeTooLong, false},
		{"at length", strings.Repeat("a", PathLengthMaximum), 0, false},
	}
	for _, constructor := range constructors {
		for _, testCase := range cases {
			wantCode := testCase.wantCode
			switch {
			case constructor.constructorName == "SandboxRootNew" && testCase.emptyOkay:
				wantCode = 0
			case constructor.constructorName == "PathElementNameNew" && testCase.emptyOkay:
				wantCode = PathRefusalCodeElementUnsafe
			}
			if gotCode := pathRefusalCodeOf(constructor.construct(testCase.pathText)); gotCode != wantCode {
				t.Errorf("%s with a path %s: refusal code %d, want %d", constructor.constructorName, testCase.caseName, gotCode, wantCode)
			}
		}
	}
}

// A file path refuses a path that names a directory, and an element refuses
// anything that is not one plain name, such as "..".
func TestFunctionalHostPathFileAndElementRefuse(t *testing.T) {
	fileConstructors := map[string]func(string) error{
		"DatabaseFileNew":     func(pathText string) error { _, err := DatabaseFileNew(pathText); return err },
		"ProfileFileNew":      func(pathText string) error { _, err := ProfileFileNew(pathText); return err },
		"BuiltProgramFileNew": func(pathText string) error { _, err := BuiltProgramFileNew(pathText); return err },
	}
	for constructorName, construct := range fileConstructors {
		for _, pathText := range []string{"out/", "out/.", "out/..", ".", ".."} {
			if err := construct(pathText); pathRefusalCodeOf(err) != PathRefusalCodeDirectory {
				t.Errorf("%s(%q): %v, want a directory refusal", constructorName, pathText, err)
			}
		}
		if err := construct("out/program.cximage"); err != nil {
			t.Errorf("%s of a plain file path: %v", constructorName, err)
		}
	}
	for _, elementText := range []string{"", "..", ".", "a/b", `a\b`, "/a", "../up"} {
		_, err := PathElementNameNew(elementText)
		if pathRefusalCodeOf(err) != PathRefusalCodeElementUnsafe || !strings.Contains(err.Error(), "unsafe name") {
			t.Errorf("PathElementNameNew(%q): %v, want an unsafe name refusal", elementText, err)
		}
	}
	outputDirectory, err := OutputDirectoryNew("saved")
	if err != nil {
		t.Fatal(err)
	}
	element, err := PathElementNameNew("main.cx")
	if err != nil {
		t.Fatal(err)
	}
	sourceDirectory, err := outputDirectory.SourceDirectoryJoin()
	if err != nil {
		t.Fatal(err)
	}
	filePath, err := sourceDirectory.ChildFileJoin(element)
	if err != nil || filePath.Text() != filepath.Join("saved", "src", "main.cx") {
		t.Errorf("ChildFileJoin: %q %v, want %q", filePath.Text(), err, filepath.Join("saved", "src", "main.cx"))
	}
}

// The workspace comes from the flag, else CXPATH, else cx in the home
// directory. An unset CXPATH never gives a root of "/", so the source
// directory is never "/src".
func TestFunctionalHostPathWorkspaceRootResolve(t *testing.T) {
	home := t.TempDir()
	homeRead := func() (string, error) { return home, nil }
	noHomeRead := func() (string, error) { return "", errors.New("$HOME is not defined") }
	emptyHomeRead := func() (string, error) { return "", nil }
	flagDirectory := t.TempDir()

	cases := []struct {
		caseName        string
		flagText        string
		environmentText string
		homeRead        func() (string, error)
		wantSource      string
	}{
		{"flag before CXPATH", flagDirectory, "/environment", homeRead, filepath.Join(flagDirectory, "src")},
		{"CXPATH before home", "", "/environment", homeRead, filepath.Join("/environment", "src")},
		{"home when CXPATH is unset", "", "", homeRead, filepath.Join(home, "cx", "src")},
		{"no home", "", "", noHomeRead, ""},
		{"empty home", "", "", emptyHomeRead, ""},
		{"NUL in CXPATH", "", "a\x00b", homeRead, ""},
	}
	for _, testCase := range cases {
		workspaceRoot, err := WorkspaceRootResolve(testCase.flagText, testCase.environmentText, testCase.homeRead)
		if testCase.wantSource == "" {
			if err == nil {
				t.Errorf("%s: resolved %q, want an error", testCase.caseName, workspaceRoot.rootText)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", testCase.caseName, err)
			continue
		}
		sourceDirectory, err := workspaceRoot.SourceDirectoryJoin()
		if err != nil || sourceDirectory.Text() != testCase.wantSource {
			t.Errorf("%s: source directory %q %v, want %q", testCase.caseName, sourceDirectory.Text(), err, testCase.wantSource)
		}
	}
}

// The zero SandboxRoot and an empty --sandbox are the working directory.
func TestFunctionalHostPathSandboxRootWorkingDirectory(t *testing.T) {
	sandboxRoot, err := SandboxRootNew("")
	if err != nil || sandboxRoot.Text() != "." || (SandboxRoot{}).Text() != "." {
		t.Errorf("SandboxRootNew(\"\"): %q %v, want \".\"", sandboxRoot.Text(), err)
	}
	sandboxRoot, err = SandboxRootNew("box")
	if err != nil || sandboxRoot.Text() != "box" {
		t.Errorf("SandboxRootNew(\"box\"): %q %v", sandboxRoot.Text(), err)
	}
}
