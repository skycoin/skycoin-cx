package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureRepositoryWrite writes files, keyed by slash separated relative
// path, into a new repository directory and returns its path.
func fixtureRepositoryWrite(test *testing.T, files map[string]string) string {
	test.Helper()
	repositoryPath := filepath.Join(test.TempDir(), "fixture")
	for relativePath, content := range files {
		fullPath := filepath.Join(repositoryPath, filepath.FromSlash(relativePath))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
			test.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o600); err != nil {
			test.Fatal(err)
		}
	}
	return repositoryPath
}

// namesCommandOutput runs the command as a user does and returns its exit
// code and its standard output with the repository path replaced by REPO.
func namesCommandOutput(test *testing.T, repositoryPath string, arguments ...string) (int, string) {
	test.Helper()
	var output, errorOutput bytes.Buffer
	exitCode := NamesCommandRun(append(arguments, repositoryPath), &output, &errorOutput)
	if errorOutput.Len() > 0 {
		test.Logf("standard error:\n%s", errorOutput.String())
	}
	return exitCode, strings.ReplaceAll(output.String(), filepath.ToSlash(repositoryPath), "REPO")
}

const fixtureCheckGo = `package demo

// Widget holds the names of rule R6 and the generic name of AGENTS.md.
type Widget struct {
	LabelString         string
	LabelText           string
	OwnerId             string
	OwnerIdentifier     string
	Timeout             int
	TimeoutMilliseconds int
	Size                int
	SizeBytes           int
	ElementNumber       int
	ElementCount        int
}

// Get says nothing about what it gets.
func Get() {}

// WidgetLabelStringFormat ends with its verb, so R6 does not apply to it.
func WidgetLabelStringFormat() {}
`

func TestFunctionalNamesCheckRepresentationAndGenericName(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, map[string]string{"t0-cx-tools-demo/demo.go": fixtureCheckGo})
	allowlistPath := filepath.Join(test.TempDir(), "allowlist.txt")
	if err := os.WriteFile(allowlistPath, []byte("# empty\n"), 0o600); err != nil {
		test.Fatal(err)
	}
	exitCode, output := namesCommandOutput(test, repositoryPath, "-check", allowlistPath)
	want := `name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|ElementNumber  (representation number, R6 takes Count or Index)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|LabelString  (representation string, R6 takes Text)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|OwnerId  (representation id, R6 takes Identifier)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|Size  (representation size, R6 takes Count or Bytes)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|Timeout  (representation timeout, R6 takes a unit, Seconds or Milliseconds)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|function||Get  (generic name Get)
0 allowlisted names
`
	if exitCode != 1 || output != want {
		test.Errorf("exit code %d, output\n%s\nwant exit code 1, output\n%s", exitCode, output, want)
	}
}

const fixtureReferencesGo = `package demo

// Widget is counted.
type Widget struct{ Count int }

// WidgetCount returns the Count of a widget.
func WidgetCount(widget Widget) int {
	label := "Count"
	_ = label
	return widget.Count
}

var widgetDefault = Widget{Count: 1}
`

const fixtureReferencesCX = `package demo

type Gauge struct {
	Count i32
}

func (gauge Gauge) GaugeRead() (reading i32) {
	reading = gauge.Count
}
`

func TestFunctionalNamesReferences(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, map[string]string{
		"t0-cx-tools-demo/demo.go": fixtureReferencesGo,
		"t0-demo-cx/demo.cx":       fixtureReferencesCX,
	})
	exitCode, output := namesCommandOutput(test, repositoryPath, "-references", "Count,WidgetCount")
	want := `Count: 2 definitions, 3 uses
REPO/t0-cx-tools-demo/demo.go:4:21 definition field of Widget
REPO/t0-cx-tools-demo/demo.go:10:16 use in WidgetCount
REPO/t0-cx-tools-demo/demo.go:13:28 use at package level
REPO/t0-demo-cx/demo.cx:4:2 definition field of Gauge
REPO/t0-demo-cx/demo.cx:8:18 use in Gauge.GaugeRead

WidgetCount: 1 definitions, 0 uses
REPO/t0-cx-tools-demo/demo.go:7:6 definition function
`
	if exitCode != 0 || output != want {
		test.Errorf("exit code %d, output\n%s\nwant exit code 0, output\n%s", exitCode, output, want)
	}

	findingsPath := filepath.Join(test.TempDir(), "findings.txt")
	findings := "name breaks the Naming section of AGENTS.md, rename it: t0-demo-cx/demo.cx|method|Gauge|GaugeRead  (example)\n1 allowlisted names\n"
	if err := os.WriteFile(findingsPath, []byte(findings), 0o600); err != nil {
		test.Fatal(err)
	}
	exitCode, output = namesCommandOutput(test, repositoryPath, "-references-file", findingsPath, "-format", "csv")
	want = "repository,language,file,line,column,name,role,kind,parent,enclosing,test_file\r\n" +
		"fixture,cx,t0-demo-cx/demo.cx,7,20,GaugeRead,definition,method,Gauge,,no\r\n"
	if exitCode != 0 || output != want {
		test.Errorf("exit code %d, output\n%q\nwant exit code 0, output\n%q", exitCode, output, want)
	}
}
