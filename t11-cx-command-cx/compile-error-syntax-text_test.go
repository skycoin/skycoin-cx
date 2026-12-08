package cx

import (
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// A syntax error names the unexpected and the expected tokens as the source
// spells them, not as the parser does.
func TestFunctionalCompileErrorSyntaxText(t *testing.T) {
	for _, testCase := range []struct {
		body string
		want string
	}{
		{"\tvar x i32 = ;\n}\n", "syntax.cx:4:14 syntax error: unexpected semicolon\n"},
		{"\tvar x i32\n\tx = ++x\n}\n", "syntax.cx:5:6 syntax error: unexpected ++\n"},
		{"\tvar x i32\n\tif x ++ {\n\t}\n}\n", "syntax.cx:5:7 syntax error: unexpected ++, expected {\n"},
		{"\tvar x i32\n", "syntax.cx:6:1 syntax error: unexpected end of file, expected } or semicolon or newline\n"},
		{"\tvar y i32\n\ty x\n}\n", "syntax.cx:5:4 syntax error: unexpected name x, expected } or semicolon or newline\n"},
		{"\tvar x i32\n\tx = i32\n}\n", "syntax.cx:5:9 syntax error: unexpected newline, expected .\n"},
	} {
		code, output := astSourceProgramRunOutputText(t, "syntax.cx", "package main\n\nfunc main() {\n"+testCase.body)
		if code != int(valuetypes.CXCompilationError) || output != "error: "+testCase.want {
			t.Errorf("exit %d, output %q, want %d and %q", code, output, valuetypes.CXCompilationError, "error: "+testCase.want)
		}
	}
	for _, testCase := range []struct {
		source string
		want   string
	}{
		{"package main\n\nfunc main() i32 i32 {\n}\n", "syntax.cx:3:17 syntax error: unexpected i32, expected {\n"},
		{"package main\n\nfunc main( {\n}\n", "syntax.cx:3:12 syntax error: unexpected {, expected ( or ) or name\n"},
	} {
		code, output := astSourceProgramRunOutputText(t, "syntax.cx", testCase.source)
		if code != int(valuetypes.CXCompilationError) || output != "error: "+testCase.want {
			t.Errorf("exit %d, output %q, want %d and %q", code, output, valuetypes.CXCompilationError, "error: "+testCase.want)
		}
	}
}
