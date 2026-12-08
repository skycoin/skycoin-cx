package cx

import (
	"os"
	"path/filepath"
	"testing"
)

// literalSource prints a literal of every scalar type and gives printf an
// extra value, whose type name printf writes.
const literalSource = `package main

func main() {
	var b bool
	b = true
	bool.print(b)
	bool.print(false)
	i8.print(-5B)
	i16.print(-300H)
	i32.print(-70000)
	i64.print(-5000000000L)
	ui8.print(200UB)
	ui16.print(60000UH)
	ui32.print(4000000000U)
	ui64.print(18000000000000000000UL)
	f32.print(1.5)
	f32.print(-0.1)
	f64.print(-0.1D)
	f64.print(1e300D)
	printf("extra\n", 7UH)
}
`

const literalPrinted = "true\nfalse\n-5\n-300\n-70000\n-5000000000\n200\n60000\n4000000000\n18000000000000000000\n1.5\n-0.1\n-0.1\n1e+300\nextra\n%!(EXTRA ui16=7)"

// TestFunctionalLiteralEveryTypePrints runs a program of literals on the old
// loop and on vm. Each literal prints the value its source text gives.
func TestFunctionalLiteralEveryTypePrints(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "literals.cx")
	if err := os.WriteFile(path, []byte(literalSource), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, executor := range []string{"--executor=old", "--executor=vm"} {
		run := executionRecordProcess(t, os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}, directory, "", executor, path)
		if run.exitCode != 0 || string(run.stdout) != literalPrinted {
			t.Errorf("%s: exit code %d, printed %q, want %q\n%s", executor, run.exitCode, run.stdout, literalPrinted, run.stderr)
		}
	}
}
