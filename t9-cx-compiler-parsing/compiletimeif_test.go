package parsing

import (
	"strings"
	"testing"

	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t7-cx-runtime-libraries"
)

func TestCompileTimeIfExpand(t *testing.T) {
	// want is the text kept, with runs of space as one space.
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"taken", "#if true {\n\tx()\n}\n", "x()"},
		{"not taken", "#if false {\n\tx()\n}\ny()\n", "y()"},
		{"else", "#if 1 > 2 { a() } #else { b() }\n", "b()"},
		{"else if", "#if false { a() } #else if 2 == 3-1 { b() } #else { c() }\n", "b()"},
		{"const", "const N = 3\n#if N*2 == 6 && \"a\"+\"b\" == \"ab\" { a() }\n", "const N = 3 a()"},
		{"iota", "const (\n\tA = iota\n\tB\n)\n#if B == 1 { a() }\n", "const ( A = iota B ) a()"},
		{"typed", "const M ui8 = 0xF0UB\n#if M &^ 0x30 == 192 && 1L << 3 == 8 { a() }\n", "const M ui8 = 0xF0UB a()"},
		{"nested", "#if true {\n#if false { a() } #else { b() }\n}\n", "b()"},
		{"strings and comments", "#if true { s := \"} #else {\" } // #if x {\n", "s := \"} #else {\" // #if x {"},
		{"affordance", "#{ x }\n", "#{ x }"},
		{"version", "#if cx.Version >= 2612020001 && !cx.ChainMode { a() }\n", "a()"},
		{"library", "#if cx.LibraryEnabled(\"net\") { a() } #else { b() }\n", "b()"},
	}
	for _, c := range cases {
		prgrm := libraries.ProgramMake()
		source := "package main\n" + c.source
		got, ok := compileTimeIfExpand(prgrm, []string{source}, []string{"main.cx"})
		kept := strings.Join(strings.Fields(strings.TrimPrefix(got[0], "package main\n")), " ")
		lines := len(got[0]) == len(source) && strings.Count(got[0], "\n") == strings.Count(source, "\n")
		if !ok || kept != c.want || !lines {
			t.Errorf("%s: got %q, %v, want %q", c.name, got[0], ok, c.want)
		}
	}
}

func TestCompileTimeIfExpandErrors(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"global", "var g i32 = 1\n#if g == 1 {\n}\n", "the condition of #if is not constant: g is not a const declared outside #if"},
		{"call", "#if f() {\n}\n", "the condition of #if is not constant: it calls f"},
		{"integer", "#if 1 {\n}\n", "the condition of #if is not constant: it is integer, not bool"},
		{"float", "#if 1.5 > 1 {\n}\n", "the condition of #if is not constant: a float 1.5 in #if, which takes integers, bools and strs"},
		{"mixed", "#if 1 == \"a\" {\n}\n", "the condition of #if is not constant: integer == str"},
		{"no brace", "#if true\n", "#if needs a condition and then {"},
		{"no condition", "#if {\n}\n", "#if needs a condition and then {"},
		{"open", "#if true {\n", "the { of #if is not closed"},
		{"stray else", "#else {\n}\n", "#else without #if before it"},
		{"else line", "#if true {\n}\n#else {\n}\n", "#else must be on the line of the } before it"},
		{"unbalanced", "#if true {\n\tf(]\n}\n", "unexpected ] in the branch of #if"},
		{"library", "#if cx.LibraryEnabled(\"gfx\") {\n}\n", "the condition of #if is not constant: cx.LibraryEnabled(\"gfx\") names no library"},
		{"builtin", "#if cx.Clock {\n}\n", "the condition of #if is not constant: cx.Clock is not a built-in constant"},
		{"division", "#if 1/0 == 1 {\n}\n", "the condition of #if is not constant: division by zero"},
	}
	for _, c := range cases {
		prgrm := libraries.ProgramMake()
		_, ok := compileTimeIfExpand(prgrm, []string{"package main\n" + c.source}, []string{"main.cx"})
		records := prgrm.CxIrState.CompileErrorList.CompileErrorListRecords
		if ok || len(records) == 0 {
			t.Errorf("%s: no error", c.name)
			continue
		}
		operand := records[0].CompileErrorRecordOperands[0]
		if got := prgrm.CxIrState.StringPool.StringPoolText(stringpool.StringGid(operand)); got != c.want {
			t.Errorf("%s: error %q, want %q", c.name, got, c.want)
		}
	}
}

// TestCompileTimeIfChain allows consts, cx.Version and cx.ChainMode in chain
// mode, where no library is enabled, and refuses the facts of the host.
func TestCompileTimeIfChain(t *testing.T) {
	prgrm := libraries.ProgramMake()
	prgrm.CxIrState.CxIrStateCompileTarget = ast.CompileTarget{CompileTargetChain: true}
	got, ok := compileTimeIfExpand(prgrm, []string{"package main\n#if cx.ChainMode && !cx.LibraryEnabled(\"terminal\") { a() }\n"}, []string{"main.cx"})
	if !ok || got[0] != "package main\n                                                     a()  \n" {
		t.Errorf("got %q, %v", got[0], ok)
	}
	for _, fact := range []string{"OS", "ARCH", "Executor"} {
		prgrm := libraries.ProgramMake()
		prgrm.CxIrState.CxIrStateCompileTarget = ast.CompileTarget{CompileTargetChain: true}
		if _, ok := compileTimeIfExpand(prgrm, []string{"package main\n#if cx." + fact + " == \"x\" {\n}\n"}, []string{"main.cx"}); ok {
			t.Errorf("cx.%s is allowed in chain mode", fact)
		}
	}
}
