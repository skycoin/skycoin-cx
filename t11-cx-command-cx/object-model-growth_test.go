package cx

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// A program with more functions, lines and arguments than the first Caps
// of their managers fills overflow pages during a compile stage, and the
// grow boundary merges them, warns and keeps every object (docs/ObjectModel.md).
func TestFunctionalObjectModelManagersGrowPastCap(t *testing.T) {
	const functionCount = 3000
	var source strings.Builder
	source.WriteString("package main\n\n")
	wantSum := 0
	for index := range functionCount {
		source.WriteString("func add" + strconv.Itoa(index) + "(x i32) (y i32) {\n\ty = x + " + strconv.Itoa(index%7) + "\n}\n\n")
		wantSum += index % 7
	}
	source.WriteString("func main() {\n\tvar s i32\n")
	for index := range functionCount {
		source.WriteString("\ts = add" + strconv.Itoa(index) + "(s)\n")
	}
	source.WriteString("\tprintf(\"%d\\n\", s)\n}\n")

	warningPath := filepath.Join(t.TempDir(), "warnings")
	warningFile, err := os.Create(warningPath)
	if err != nil {
		t.Fatal(err)
	}
	savedStderr := os.Stderr
	os.Stderr = warningFile
	code, output := astSourceProgramRunOutputText(t, "managers.cx", source.String())
	os.Stderr = savedStderr
	if err := warningFile.Close(); err != nil {
		t.Fatal(err)
	}
	if code != int(valuetypes.CXSuccess) || output != strconv.Itoa(wantSum)+"\n" {
		t.Fatalf("exit %d, output %q, want 0 and %d", code, output, wantSum)
	}
	warnings, err := os.ReadFile(warningPath)
	if err != nil {
		t.Fatal(err)
	}
	// A manager with overflow pages is merged into an array of the slots it
	// used plus a quarter more.
	for _, growth := range []string{
		"CXFunctionMng grew from Cap 2048 to 3751",
		"CXFunctionMng grew from Cap 3751 to 7502",
		"CXLineMng grew from Cap 2048 to 15002",
		"CXArgumentMng grew from Cap 8192 to 30006",
	} {
		if !strings.Contains(string(warnings), "warning: object model "+growth+"\n") {
			t.Errorf("no warning %q in:\n%s", growth, warnings)
		}
	}
}
