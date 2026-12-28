package cx

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	astbuild "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	interpreter "github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
)

// decimalParseCases are the texts the string.ParseDecimal operations are
// checked with against strconv.ParseInt and strconv.ParseUint.
var decimalParseCases = []string{
	"", "0", "7", "-7", "+7", "-", "+", "--1", "1_000", "0x10", " 1", "1 ", "12a", "007", "-0", "1:", "/1",
	"127", "128", "-128", "-129", "255", "256", "32767", "32768", "-32768", "-32769", "65535", "65536",
	"2147483647", "2147483648", "-2147483648", "-2147483649", "4294967295", "4294967296",
	"9223372036854775807", "9223372036854775808", "-9223372036854775808", "-9223372036854775809",
	"18446744073709551615", "18446744073709551616", "99999999999999999999999",
}

// decimalParseOperation is one string.ParseDecimal operation, the CX type it
// returns, its size in bits and whether it is signed.
type decimalParseOperation struct {
	operationTypeName string
	operationBitCount int
	operationSigned   bool
}

var decimalParseOperations = []decimalParseOperation{
	{"i8", 8, true}, {"i16", 16, true}, {"i32", 32, true}, {"i64", 64, true},
	{"ui8", 8, false}, {"ui16", 16, false}, {"ui32", 32, false}, {"ui64", 64, false},
}

// decimalParseOperationName returns the CX name of the operation, such as
// string.ParseDecimalUI16.
func decimalParseOperationName(operation decimalParseOperation) string {
	return "string.ParseDecimal" + strings.ToUpper(operation.operationTypeName)
}

// decimalParseExpected returns the text strconv parses text to for the
// operation, and whether strconv parses it.
func decimalParseExpected(operation decimalParseOperation, text string) (string, bool) {
	if operation.operationSigned {
		number, err := strconv.ParseInt(text, 10, operation.operationBitCount)
		return strconv.FormatInt(number, 10), err == nil
	}
	number, err := strconv.ParseUint(text, 10, operation.operationBitCount)
	return strconv.FormatUint(number, 10), err == nil
}

// TestFunctionalStringParseDecimalAgreesWithStrconv runs each
// string.ParseDecimal operation on edge cases. A text strconv parses prints
// the same number, on the old loop and, for i32 and i64, on vm. A text
// strconv refuses ends the run with a runtime error.
func TestFunctionalStringParseDecimalAgreesWithStrconv(t *testing.T) {
	for _, operation := range decimalParseOperations {
		operationName := decimalParseOperationName(operation)
		var valid, want, refused []string
		for _, text := range decimalParseCases {
			if expected, parsed := decimalParseExpected(operation, text); parsed {
				valid = append(valid, text)
				want = append(want, expected)
			} else {
				refused = append(refused, text)
			}
		}
		var source strings.Builder
		source.WriteString("package main\n\nimport \"sys/string\"\n\nfunc main() {\n")
		for _, text := range valid {
			fmt.Fprintf(&source, "\t%s.print(%s(%q))\n", operation.operationTypeName, operationName, text)
		}
		source.WriteString("}\n")
		directory := t.TempDir()
		path := filepath.Join(directory, "parse.cx")
		if err := os.WriteFile(path, []byte(source.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		executors := []string{"--executor=old"}
		if operation.operationTypeName == "i32" || operation.operationTypeName == "i64" {
			executors = append(executors, "--executor=vm")
		}
		for _, executor := range executors {
			run := executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, "", executor, path)
			if run.exitCode != 0 {
				t.Fatalf("%s %s: exit code %d\n%s", operationName, executor, run.exitCode, run.stderr)
			}
			lines := strings.Split(strings.TrimSuffix(string(run.stdout), "\n"), "\n")
			if len(lines) != len(want) {
				t.Fatalf("%s %s printed %d lines, want %d\n%s", operationName, executor, len(lines), len(want), run.stdout)
			}
			for index, text := range valid {
				if lines[index] != want[index] {
					t.Errorf("%s(%q) %s printed %s, want %s", operationName, text, executor, lines[index], want[index])
				}
			}
		}
		initProgram()
		for _, text := range refused {
			discardStdout(t)
			refusedSource := fmt.Sprintf("package main\n\nimport \"sys/string\"\n\nfunc main() {\n\t%s.print(%s(%q))\n}\n", operation.operationTypeName, operationName, text)
			compileRunSources(t, []string{"refused.cx"}, []string{refusedSource})
			if err := interpreter.RunCompiled(astbuild.AST, 0, nil); err != nil {
				t.Fatalf("%s(%q): run returned %v", operationName, text, err)
			}
			if !astbuild.AST.RuntimeError.RuntimeErrorRecordRaised {
				t.Errorf("%s(%q) ran without a runtime error, strconv refuses it", operationName, text)
			}
		}
	}
}
