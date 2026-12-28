package cx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-lower"
)

// buildCallGraphTestMutual is a program whose up and down call each other.
const buildCallGraphTestMutual = `package main

func down(n i32) (out i32) {
	if n > 0 {
		out = up(n - 1)
	}
}

func up(n i32) (out i32) {
	out = down(n)
}

func main() {
	i32.print(down(3))
}
`

// TestFunctionalBuildCallGraphReport checks the warning on a call that closes a cycle,
// the error in its place with refuse, and the depth and stack line of a
// program without one (decision D144).
func TestFunctionalBuildCallGraphReport(t *testing.T) {
	for _, c := range []struct {
		name          string
		source        string
		quiet         bool
		refuse        bool
		want          string
		wantRecursive bool
	}{
		{"recursive.cx", buildCallGraphTestMutual, false, false, "cx build: warning: recursive.cx:10: recursive call of down from up, the call depth of this program is not known at build time\n", true},
		{"recursive.cx", buildCallGraphTestMutual, false, true, "cx build: error: recursive.cx:10: recursive call of down from up, the call depth of this program is not known at build time\n", true},
		{"direct.cx", `package main

func count(n i32) (out i32) {
	if n > 0 {
		out = count(n-1) + 1
	}
}

func main() {
	i32.print(count(3))
}
`, false, true, "cx build: error: direct.cx:5: recursive call of count from count, the call depth of this program is not known at build time\n", true},
		{"repeated.cx", `package main

func down(n i32) (out i32) {
	if n > 0 {
		out = down(n-1) + up(n-1)
	}
}

func up(n i32) (out i32) {
	if n > 0 {
		out = down(n-1) + down(n-2)
		out = out + up(n-1)
		out = out + up(n-2) + down(n-3)
	}
}

func main() {
	i32.print(down(3))
}
`, false, false, "cx build: warning: repeated.cx:5: recursive call of down from down, the call depth of this program is not known at build time\n" +
			"cx build: warning: repeated.cx:11: recursive call of down from up, the call depth of this program is not known at build time\n" +
			"cx build: warning: repeated.cx:12: recursive call of up from up, the call depth of this program is not known at build time\n" +
			"cx build: warning: repeated.cx:13: recursive call of up from up, the call depth of this program is not known at build time\n" +
			"cx build: warning: repeated.cx:13: recursive call of down from up, the call depth of this program is not known at build time\n", true},
		{"chain.cx", `package main

func leaf(n i32) (out i32) {
	out = n + 1
}

func middle(n i32) (out i32) {
	out = leaf(n) * 2
}

func main() {
	i32.print(middle(3))
	i32.print(leaf(1))
}
`, false, true, "cx build: call depth 2 (main -> middle -> leaf), stack 28 of 1048576 bytes\n", false},
		{"chain.cx", `package main

func main() {
	i32.print(1)
}
`, true, false, "", false},
	} {
		initProgram()
		compileRunSources(t, []string{c.name}, []string{c.source})
		image, failures := lower.Program(astbuild.AST)
		if len(failures) > 0 {
			t.Fatalf("%s does not lower: %+v", c.name, failures)
		}
		got, recursive := buildCallGraphReport(&image, c.quiet, c.refuse)
		if got != c.want || recursive != c.wantRecursive {
			t.Errorf("%s reports %q recursive %v, want %q recursive %v", c.name, got, recursive, c.want, c.wantRecursive)
		}
	}
}

// TestFunctionalBuildRecursionRefuse checks that cx build --recursion-refuse fails at
// compile time on a recursive program and writes no output, builds one
// without recursion, and is refused with the core target.
func TestFunctionalBuildRecursionRefuse(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mutual.cx"), []byte(buildCallGraphTestMutual), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "flat.cx"), []byte("package main\n\nfunc main() {\n\ti32.print(1)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	harness := executionRecordHarnessNew(t)
	for _, c := range []struct {
		source   string
		target   string
		wantCode int
		wantText string
	}{
		{"mutual.cx", buildTargetImage, valuetypes.CXCompilationError, "cx build: error: mutual.cx:10: recursive call of down from up"},
		{"flat.cx", buildTargetImage, valuetypes.CXSuccess, ""},
		{"flat.cx", buildTargetCore, valuetypes.CXCompilationError, "--recursion-refuse needs --target=llvm or image"},
	} {
		output := filepath.Join(dir, strings.TrimSuffix(c.source, ".cx")+"."+c.target)
		build := executionRecordProcess(t, harness.executable, []string{"CX_TEST_RUN_MAIN=1"}, dir, "", buildCommand, "--target="+c.target, "--recursion-refuse", c.source, "-o", output)
		if build.exitCode != c.wantCode || !strings.Contains(string(build.stderr), c.wantText) {
			t.Errorf("%s %s: exit code %d, stderr %q, want %d and %q", c.source, c.target, build.exitCode, build.stderr, c.wantCode, c.wantText)
		}
		if _, err := os.Stat(output); (err == nil) != (c.wantCode == valuetypes.CXSuccess) {
			t.Errorf("%s %s: output written %v, want %v", c.source, c.target, err == nil, c.wantCode == valuetypes.CXSuccess)
		}
	}
}
