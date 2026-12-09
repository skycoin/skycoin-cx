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

// Every constructor refuses an empty path, a NUL byte, a path over 255 bytes
// and any byte that is not printable ASCII, and accepts 255 printable bytes.
func TestFunctionalHostPathConstructorsRefuse(t *testing.T) {
	constructors := []struct {
		constructorName string
		construct       func(string) error
	}{
		{"PathNew", func(pathText string) error { _, err := PathNew(pathText); return err }},
		{"DatabaseFileNew", func(pathText string) error { _, err := DatabaseFileNew(pathText); return err }},
		{"ProfileFileNew", func(pathText string) error { _, err := ProfileFileNew(pathText); return err }},
		{"BuiltProgramFileNew", func(pathText string) error { _, err := BuiltProgramFileNew(pathText); return err }},
		{"SourceFileNew", func(pathText string) error { _, err := SourceFileNew(pathText); return err }},
		{"NetReplayRecordFileNew", func(pathText string) error { _, err := NetReplayRecordFileNew(pathText); return err }},
		{"CoreDirectoryNew", func(pathText string) error { _, err := CoreDirectoryNew(pathText); return err }},
		{"HostTraceFileNew", func(pathText string) error { _, err := HostTraceFileNew(pathText); return err }},
		{"ChainFileNew", func(pathText string) error { _, err := ChainFileNew(pathText); return err }},
		{"ShellScriptFileNew", func(pathText string) error { _, err := ShellScriptFileNew(pathText); return err }},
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
		{"of 256 bytes", strings.Repeat("a", 256), PathRefusalCodeTooLong, false},
		{"of 255 bytes", strings.Repeat("a", 255), 0, false},
		{"with an accent", "café", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"in CJK", "日本", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"with an emoji", "a\U0001f600", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"with a tab", "a\tb", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"with byte 0x01", "a\x01b", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"with byte 0x1f", "a\x1fb", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"with DEL", "a\x7fb", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"with byte 0x80", "a\x80b", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"of 255 accented bytes", strings.Repeat("é", 127) + "a", PathRefusalCodeByteOutsidePrintableAscii, false},
		{"with a space and tildes", "my file~ (2) !#$%&'+,;=@[]^_`{}~", 0, false},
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
	_, err := PathNew("ab/cé")
	if want := `path "ab/cé" holds byte 0xc3 at offset 4, a path holds only printable ASCII, 0x20 to 0x7e`; err == nil || err.Error() != want {
		t.Errorf("PathNew of a non-ASCII path: %v, want %s", err, want)
	}
	_, err = PathNew(strings.Repeat("a", 256))
	if want := "path of 256 bytes is longer than 255"; err == nil || err.Error() != want {
		t.Errorf("PathNew of 256 bytes: %v, want %s", err, want)
	}
}

// A file path refuses a path that names a directory, and an element refuses
// anything that is not one plain name, such as "..".
func TestFunctionalHostPathFileAndElementRefuse(t *testing.T) {
	fileConstructors := map[string]func(string) error{
		"DatabaseFileNew":     func(pathText string) error { _, err := DatabaseFileNew(pathText); return err },
		"ProfileFileNew":      func(pathText string) error { _, err := ProfileFileNew(pathText); return err },
		"BuiltProgramFileNew": func(pathText string) error { _, err := BuiltProgramFileNew(pathText); return err },
		"SourceFileNew":       func(pathText string) error { _, err := SourceFileNew(pathText); return err },
		"NetReplayRecordFileNew": func(pathText string) error {
			_, err := NetReplayRecordFileNew(pathText)
			return err
		},
		"HostTraceFileNew":   func(pathText string) error { _, err := HostTraceFileNew(pathText); return err },
		"ChainFileNew":       func(pathText string) error { _, err := ChainFileNew(pathText); return err },
		"ShellScriptFileNew": func(pathText string) error { _, err := ShellScriptFileNew(pathText); return err },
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
	coreDirectory, err := CoreDirectoryNew("bin")
	if err != nil {
		t.Fatal(err)
	}
	corePath, err := coreDirectory.CoreFileJoin("cxcore-cipher")
	if err != nil || corePath.Text() != filepath.Join("bin", "cxcore-cipher") {
		t.Errorf("CoreFileJoin: %q %v, want %q", corePath.Text(), err, filepath.Join("bin", "cxcore-cipher"))
	}
	if _, err := coreDirectory.CoreFileJoin(strings.Repeat("c", 252)); pathRefusalCodeOf(err) != PathRefusalCodeTooLong {
		t.Errorf("CoreFileJoin over 255 bytes: %v, want a length refusal", err)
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
		{"non-ASCII home", "", "", func() (string, error) { return "/home/josé", nil }, ""},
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
