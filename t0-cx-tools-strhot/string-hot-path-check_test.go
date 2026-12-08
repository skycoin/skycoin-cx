package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("STRHOT_RUN_MAIN") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// strhotFixtureFiles are a module with the path of skycoin-cx: an opcode
// whose calls reach a string operation of each category, coded sites,
// reporters, an opcode of the cxfx build and a code table.
var strhotFixtureFiles = map[string]string{
	"go.mod": `module github.com/skycoin/skycoin-cx

go 1.24
`,
	"strhot-codes.txt": `# code CLASS STATUS file function
STRHOT-001 P open t4-cx-runtime-opcodes/op.go coded
STRHOT-002 O open t4-cx-runtime-opcodes/op.go line
STRHOT-003 E open t4-cx-runtime-opcodes/op.go gone
STRHOT-004 I removed t4-cx-runtime-opcodes/op.go older
STRHOT-005 O cxfx t6-cx-library-graphics/graphics.go OpGraphicsName
STRHOT-006 B boundary t6-cx-library-graphics/graphics.go graphicsName
STRHOT-007 B boundary t4-cx-runtime-opcodes/op.go gone
`,
	"t3-cx-core-ast/ast.go": `package ast

// CXProgram is a program.
type CXProgram struct{}

// CXValue is a value.
type CXValue struct{}
`,
	"t4-cx-runtime-opcodes/op.go": `package opcodes

import (
	"errors"
	"fmt"
	"strings"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// OpPlain is an opcode, a root of the run path.
func OpPlain(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	plain("s", nil, nil)
	_ = coded("s")
	line(nil)
	reportedCaller(1)
	reportedText("s")
}

func plain(s string, b []byte, m map[string]int) {
	_ = s + "x"
	_ = s == "y"
	_ = string(b)
	_ = m[s]
	fmt.Println(1)
	_ = strings.ToUpper(s)
	_ = errors.Is(nil, nil)
	_ = errors.New("x")
	_ = len(b)
	panic("constant")
}

// VIOLATION STRHOT-001: P, print.
func coded(s string) string {
	return s + "!"
}

func line(b []byte) {
	// VIOLATION STRHOT-002: E, failure.
	_ = string(b)
	_ = b[0]
}

// STRHOT REPORTER: reports a number.
func reported(n int) {
	_ = fmt.Sprint(n)
	panic("constant")
}

// STRHOT REPORTER: takes a string, which a reporter may not.
func reportedText(s string) {
	_ = s + "x"
}

func reportedCaller(n int) {
	reported(n)
}

func unreached(s string) string {
	return s + "?"
}

type opcodeHolder struct{}

// OpMethod has the parameters of an opcode and a receiver, so it is no root.
func (opcodeHolder) OpMethod(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	_ = unreached("m")
}

// OpResult has the parameters of an opcode and a result, so it is no root.
func OpResult(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) string {
	return unreached("r")
}
`,
	"t6-cx-library-graphics/doc.go": `package graphics
`,
	"t6-cx-library-graphics/graphics.go": `//go:build cxfx

package graphics

import "github.com/skycoin/skycoin-cx/t3-cx-core-ast"

// OpGraphicsName is an opcode of the cxfx build.
func OpGraphicsName(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	// VIOLATION STRHOT-005: O, graphics.
	_ = graphicsName("a") + "b"
}

func graphicsName(s string) string { return s }
`,
	"t11-cx-command-cx/program-run.go": `package main

import (
	_ "github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes"
	_ "github.com/skycoin/skycoin-cx/t6-cx-library-graphics"
)

func main() {}
`,
	"bad.txt": `STRHOT-001 P shut t4-cx-runtime-opcodes/op.go coded
`,
	"short.txt": `STRHOT-001 P open t4-cx-runtime-opcodes/op.go
`,
	"dup.txt": `STRHOT-001 P open t4-cx-runtime-opcodes/op.go coded
STRHOT-001 P open t4-cx-runtime-opcodes/op.go coded
`,
}

// strhotCommandRun runs the command in the fixture directory with arguments
// and returns its exit code and its standard output.
func strhotCommandRun(t *testing.T, directory string, arguments ...string) (int, string) {
	t.Helper()
	command := exec.Command(os.Args[0], arguments...)
	command.Dir = directory
	command.Env = append(os.Environ(), "STRHOT_RUN_MAIN=1", "GOWORK=off", "GOFLAGS=")
	var output, errorOutput bytes.Buffer
	command.Stdout, command.Stderr = &output, &errorOutput
	err := command.Run()
	exitCode := 0
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		exitCode = exitError.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return exitCode, output.String() + errorOutput.String()
}

// TestIntegrationStrhotReport runs the command on the fixture module in each
// mode, with and without the cxfx build tag, and with a code table that has
// an unknown status, a short line or a code listed twice.
func TestIntegrationStrhotReport(t *testing.T) {
	directory := t.TempDir()
	for relativePath, content := range strhotFixtureFiles {
		fullPath := filepath.Join(directory, filepath.FromSlash(relativePath))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	reportDefault := `t4-cx-runtime-opcodes/op.go:13: OpPlain: strarg on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:14: OpPlain: strresult on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:17: OpPlain: strarg on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:21: plain: concat on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:22: plain: compare on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:23: plain: conv on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:24: plain: maplookup on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:25: plain: fmt on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:26: plain: strings on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:28: plain: errors on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:40: STRHOT-002 says class "E", strhot-codes.txt O
t4-cx-runtime-opcodes/op.go:51-53: github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes.reportedText: a STRHOT reporter takes a string parameter
STRHOT-003 has no site on the run path, mark it removed in strhot-codes.txt
STRHOT-007 has no site on the run path, mark it removed in strhot-codes.txt
12 string operation lines on the run path, open codes I 0, O 1, P 1, E 1, B 0, boundary codes 1
`
	cases := []struct {
		arguments []string
		exitCode  int
		output    string
	}{
		{nil, 1, reportDefault},
		{[]string{"-tags", "cxfxextra"}, 1, reportDefault},
		{[]string{"-tags", "ptr64,cxfx"}, 1, `t4-cx-runtime-opcodes/op.go:13: OpPlain: strarg on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:14: OpPlain: strresult on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:17: OpPlain: strarg on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:21: plain: concat on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:22: plain: compare on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:23: plain: conv on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:24: plain: maplookup on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:25: plain: fmt on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:26: plain: strings on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:28: plain: errors on the run path without a STRHOT code
t4-cx-runtime-opcodes/op.go:40: STRHOT-002 says class "E", strhot-codes.txt O
t4-cx-runtime-opcodes/op.go:51-53: github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes.reportedText: a STRHOT reporter takes a string parameter
STRHOT-003 has no site on the run path, mark it removed in strhot-codes.txt
STRHOT-006 has no site on the run path, mark it removed in strhot-codes.txt
STRHOT-007 has no site on the run path, mark it removed in strhot-codes.txt
13 string operation lines on the run path, open codes I 0, O 2, P 1, E 1, B 0, boundary codes 2
`},
		{[]string{"-l"}, 0, `	t4-cx-runtime-opcodes/op.go:13	OpPlain	strarg
	t4-cx-runtime-opcodes/op.go:14	OpPlain	strresult
	t4-cx-runtime-opcodes/op.go:17	OpPlain	strarg
	t4-cx-runtime-opcodes/op.go:21	plain	concat
	t4-cx-runtime-opcodes/op.go:22	plain	compare
	t4-cx-runtime-opcodes/op.go:23	plain	conv
	t4-cx-runtime-opcodes/op.go:24	plain	maplookup
	t4-cx-runtime-opcodes/op.go:25	plain	fmt
	t4-cx-runtime-opcodes/op.go:26	plain	strings
	t4-cx-runtime-opcodes/op.go:28	plain	errors
STRHOT-001	t4-cx-runtime-opcodes/op.go:35	coded	concat
STRHOT-002	t4-cx-runtime-opcodes/op.go:40	line	conv
`},
		{[]string{"-inventory", "-why"}, 0, `O	t4-cx-runtime-opcodes/op.go:13	OpPlain	strarg
		t4-cx-runtime-opcodes.OpPlain
O	t4-cx-runtime-opcodes/op.go:14	OpPlain	strresult
		t4-cx-runtime-opcodes.OpPlain
O	t4-cx-runtime-opcodes/op.go:17	OpPlain	strarg
		t4-cx-runtime-opcodes.OpPlain
E	t4-cx-runtime-opcodes/op.go:21	plain	concat
		t4-cx-runtime-opcodes.plain < t4-cx-runtime-opcodes.OpPlain
E	t4-cx-runtime-opcodes/op.go:22	plain	compare
		t4-cx-runtime-opcodes.plain < t4-cx-runtime-opcodes.OpPlain
E	t4-cx-runtime-opcodes/op.go:23	plain	conv
		t4-cx-runtime-opcodes.plain < t4-cx-runtime-opcodes.OpPlain
E	t4-cx-runtime-opcodes/op.go:24	plain	maplookup
		t4-cx-runtime-opcodes.plain < t4-cx-runtime-opcodes.OpPlain
E	t4-cx-runtime-opcodes/op.go:25	plain	fmt
		t4-cx-runtime-opcodes.plain < t4-cx-runtime-opcodes.OpPlain
E	t4-cx-runtime-opcodes/op.go:26	plain	strings
		t4-cx-runtime-opcodes.plain < t4-cx-runtime-opcodes.OpPlain
E	t4-cx-runtime-opcodes/op.go:28	plain	errors
		t4-cx-runtime-opcodes.plain < t4-cx-runtime-opcodes.OpPlain
`},
		{[]string{"-functions"}, 0, `t4-cx-runtime-opcodes/op.go:12-18	github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes.OpPlain
t4-cx-runtime-opcodes/op.go:20-31	github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes.plain
t4-cx-runtime-opcodes/op.go:34-36	github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes.coded
t4-cx-runtime-opcodes/op.go:38-42	github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes.line
t4-cx-runtime-opcodes/op.go:55-57	github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes.reportedCaller
`},
		{[]string{"-codes", "bad.txt"}, 2, "bad.txt:1: want STRHOT-nnn CLASS open|removed|cxfx|boundary|boundary-cxfx file function\n"},
		{[]string{"-codes", "short.txt"}, 2, "short.txt:1: want STRHOT-nnn CLASS open|removed|cxfx|boundary|boundary-cxfx file function\n"},
		{[]string{"-codes", "dup.txt"}, 2, "dup.txt:2: STRHOT-001 listed twice\n"},
	}
	for _, run := range cases {
		exitCode, output := strhotCommandRun(t, directory, run.arguments...)
		if exitCode != run.exitCode || output != run.output {
			t.Errorf("strhot %s: exit code %d, output\n%s\nwant exit code %d, output\n%s", strings.Join(run.arguments, " "), exitCode, output, run.exitCode, run.output)
		}
	}
}
