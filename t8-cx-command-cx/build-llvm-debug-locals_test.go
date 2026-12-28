package cx

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// buildLlvmDebugLocalsSource has locals of each kind of type, declared in
// one order and used in another, and two literals that stay constants.
const buildLlvmDebugLocalsSource = `
package main

type point struct {
	x i32
	y i32
}

func add(a i32, b i32) (c i32) {
	c = a + b
}

func main() {
	var first i32
	var second i32
	var third i32
	var p point
	var q *i32
	var row [3]i32
	var pair [2]point
	var grid [2][3]i32
	var pointers [2]*i32
	var listed [3]i32
	listed = [3]i32{11, 12, 13}
	again, more := 1, 2
	again, other := 3, 4
	third = add(1234567, 7654321)
	second = third
	first = second
	p.x = first
	q = &first
	row[1] = *q
	pair[1].y = 5
	grid[1][2] = 6
	pointers[0] = q
	i32.print(row[1] + p.x + pair[1].y + grid[1][2] + *pointers[0] + listed[2] + again + more + other)
}
`

// cx build --target=llvm --llvm-debug names each local of a function in
// frame order with its type, and passes the literals of a call as
// constants, so the lowered local and read only tables reach the module.
func TestFunctionalBuildLlvmDebugLocalsAndLiterals(t *testing.T) {
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "tables.cx"), []byte(strings.TrimPrefix(buildLlvmDebugLocalsSource, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	build := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, directory, "", buildCommand, "--target="+buildTargetLlvm, "--llvm-debug", "tables.cx", "-o", "tables.ll")
	if build.exitCode != valuetypes.CXSuccess {
		t.Fatalf("cx build exit code %d, stderr %s", build.exitCode, build.stderr)
	}
	module, err := os.ReadFile(filepath.Join(directory, "tables.ll"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(module)
	previous := -1
	for _, name := range []string{"a", "b", "c", "second", "third", "p", "q", "row", "pair"} {
		at := strings.Index(text, `!DILocalVariable(name: "`+name+`"`)
		if at < 0 || at < previous {
			t.Errorf("local %s is at %d of the module, after the local before it at %d", name, at, previous)
		}
		previous = at
	}
	for _, want := range []string{`name: "point", baseType:`, `name: "*i32", baseType:`, `name: "[2]point", baseType:`, `@"cx.0.add"(i32 1234567, i32 7654321)`} {
		if !strings.Contains(text, want) {
			t.Errorf("the module lacks %s", want)
		}
	}
	// A short declaration that reuses a local declares it once.
	if count := strings.Count(text, `!DILocalVariable(name: "again"`); count != 1 {
		t.Errorf("the module declares the local again %d times, want once", count)
	}
	// Every literal is read as a constant, never loaded from a fixed address.
	if load := regexp.MustCompile(`= getelementptr inbounds i8, ptr @cx_mem, i64 [0-9]+(, !dbg ![0-9]+)?\n`).FindString(text); load != "" {
		t.Errorf("the module loads a literal from cx_mem: %s", load)
	}
}
