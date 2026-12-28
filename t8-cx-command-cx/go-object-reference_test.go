package cx

import (
	"strings"
	"testing"
)

// A Go object crosses into CX as an i32 reference. ReferenceRelease frees
// it, and a released, unknown or mistyped reference ends the run with a
// runtime error that names it, never a Go panic. Each run starts with an
// empty table.
func TestFunctionalGoObjectReference(t *testing.T) {
	const header = "package main\n\nimport \"sys/gostrings\"\nimport \"sys/string\"\n\nfunc main() {\n"
	const counted = `	var builder i32 = gostrings.BuilderNew()
	var written i32
	var failure str
	written, failure = gostrings.BuilderWriteString(builder, "Gopher")
	string.PrintLine(gostrings.BuilderString(builder))
	i32.print(gostrings.ReferenceCount())
	gostrings.ReferenceRelease(builder)
	i32.print(gostrings.ReferenceCount())
	var next i32 = gostrings.BuilderNew()
	i32.print(gostrings.ReferenceCount())
`
	runs := []struct {
		name   string
		body   string
		output string
	}{
		{"released", counted + "\tstring.PrintLine(gostrings.BuilderString(builder))\n", "Go object reference 1 is released or was never made"},
		{"unknown", "\tstring.PrintLine(gostrings.BuilderString(12345))\n", "Go object reference 12345 is released or was never made"},
		{"mistyped", "\tvar reader i32 = gostrings.NewReader(\"Gopher\")\n\tstring.PrintLine(gostrings.BuilderString(reader))\n", "Go object reference 1 is not a *strings.Builder"},
		{"released twice", counted + "\tgostrings.ReferenceRelease(builder)\n", "Go object reference 1 is released or was never made"},
	}
	for _, run := range runs {
		for _, executor := range []string{"old", "auto"} {
			code, output := extensionTestRun(t, header+run.body+"}\n", "--executor="+executor)
			if code == 0 || !strings.Contains(output, run.output) || strings.Contains(output, "goroutine ") {
				t.Errorf("%s on %s: exit %d, output %q, want an error with %q", run.name, executor, code, output, run.output)
			}
			if strings.Contains(run.body, "ReferenceCount") && !strings.HasPrefix(output, "Gopher\n1\n0\n1\n") {
				t.Errorf("%s on %s: output %q, want Gopher and the counts 1 0 1 first", run.name, executor, output)
			}
		}
	}
}

// A list.List holds CX i32 values and walks from Front with ElementNext, a
// sha256 digest crosses as a []ui8, and an object passed where a function
// takes an interface it does not satisfy names the interface.
func TestFunctionalGoObjectReferenceListDigest(t *testing.T) {
	const program = `package main

import "sys/golist"
import "sys/gosha256"
import "sys/gofnv"
import "sys/gohex"
import "sys/string"

func main() {
	var values i32 = golist.New()
	var element i32 = golist.ListPushBack(values, 7)
	element = golist.ListPushBack(values, 9)
	element = golist.ListPushFront(values, 5)
	for element = golist.ListFront(values); element != 0; element = golist.ElementNext(element) {
		i32.print(golist.ElementValue(element))
	}
	var digest []ui8 = gosha256.Sum256([]ui8{97UB, 98UB, 99UB})
	string.PrintLine(gohex.EncodeToString(digest))
	var hash i32 = gosha256.New()
	ui32.print(gofnv.Hash32Sum32(hash))
}
`
	const want = "5\n7\n9\nba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad\n"
	for _, executor := range []string{"old", "auto"} {
		code, output := extensionTestRun(t, program, "--executor="+executor)
		if code == 0 || !strings.HasPrefix(output, want) || !strings.Contains(output, "is not a hash.Hash32") || strings.Contains(output, "goroutine ") {
			t.Errorf("on %s: exit %d, output %q, want %q then an error that names hash.Hash32", executor, code, output, want)
		}
	}
}
