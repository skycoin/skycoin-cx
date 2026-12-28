package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// goStandardLibrarySectionMark starts the output of each call of an oracle,
// as t0-cx-tools-gobindings writes it.
const goStandardLibrarySectionMark = "\x00section "

// Each function of the bound Go standard library gives in CX what it gives
// in Go: testdata/<package>.cx calls each with sample inputs, and
// testdata/<package>-oracle.txt is the Go program of the same calls, both
// written by t0-cx-tools-gobindings. The oracle runs with the Go of the host,
// since math gives other last digits on other CPUs, such as arm64, where Go
// fuses multiplies and adds. Without go the test compares with
// testdata/<package>.txt, the oracle's output on the machine that wrote it.
func TestFunctionalGoStandardLibrary(t *testing.T) {
	programs, err := filepath.Glob("../t5-cx-library-gostd/testdata/*.cx")
	if err != nil || len(programs) == 0 {
		t.Fatalf("no programs: %v", err)
	}
	_, goMissing := exec.LookPath("go")
	for _, program := range programs {
		base := strings.TrimSuffix(program, ".cx")
		want := mustRead(t, base+".txt")
		if goMissing == nil {
			want = goStandardLibraryOracleRun(t, mustRead(t, base+"-oracle.txt"))
		}
		for _, executor := range []string{"old", "auto"} {
			code, output, _ := sourceRunStreams(t, "library.cx", mustRead(t, program), "--executor="+executor)
			if code != 0 || output != want {
				t.Errorf("%s on %s: exit %d, first difference: %s", filepath.Base(program), executor, code, firstDifference(output, want))
			}
		}
	}
}

// goStandardLibraryOracleRun runs the Go source of an oracle and returns its
// output without the section marks.
func goStandardLibraryOracleRun(t *testing.T, source string) string {
	t.Helper()
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "oracle.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "run", "oracle.go")
	command.Dir = directory
	command.Env = append(os.Environ(), "GO111MODULE=off", "GOFLAGS=")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("oracle: %v\n%s", err, output)
	}
	var expected strings.Builder
	for _, section := range strings.Split(string(output), goStandardLibrarySectionMark)[1:] {
		_, body, _ := strings.Cut(section, "\n")
		expected.WriteString(body)
	}
	return expected.String()
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// firstDifference shows the first line where got and want differ.
func firstDifference(got string, want string) string {
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	for index := 0; index < len(gotLines) || index < len(wantLines); index++ {
		var gotLine, wantLine string
		if index < len(gotLines) {
			gotLine = gotLines[index]
		}
		if index < len(wantLines) {
			wantLine = wantLines[index]
		}
		if gotLine != wantLine {
			context := ""
			for back := index; back >= 0 && back > index-6; back-- {
				if back < len(wantLines) && wantLines[back] != "" && !strings.ContainsAny(wantLines[back][:1], "-0123456789") {
					context = wantLines[back]
					break
				}
			}
			return "line " + strconv.Itoa(index+1) + " near " + context + ": got " + strconv.Quote(gotLine) + ", want " + strconv.Quote(wantLine)
		}
	}
	return "none"
}

// gotime.Parse gives the same time in every time zone of the computer. EDT is
// four hours behind UTC in New York and an unknown name in UTC.
func TestFunctionalGoTimeParseOfHostTimeZone(t *testing.T) {
	const source = "package main\n\nimport \"sys/gotime\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar parsed i32\n\tvar failure str\n\tparsed, failure = gotime.Parse(\"2006-01-02 15:04 MST\", \"2026-07-01 12:00 EDT\")\n\tstring.PrintLine(failure)\n\ti64.print(gotime.TimeUnix(parsed))\n}\n"
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no time zone table:", err)
	}
	hostLocation := time.Local
	defer func() { time.Local = hostLocation }()
	var outputs []string
	for _, location := range []*time.Location{time.UTC, newYork} {
		time.Local = location
		code, output := extensionTestRun(t, source)
		if code != 0 {
			t.Fatalf("%s: exit %d, output %q", location, code, output)
		}
		outputs = append(outputs, output)
	}
	if outputs[0] != outputs[1] {
		t.Errorf("in UTC %q, in New York %q", outputs[0], outputs[1])
	}
}
