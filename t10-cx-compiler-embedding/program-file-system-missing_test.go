package embedding

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// A host that enables the file library and sets no ProgramFileSystem gives a
// program file commands that fail, and an empty working directory.
func TestFunctionalProgramFileSystemMissing(t *testing.T) {
	prgrm := ProgramNew()
	prgrm.ProgramLibrariesEnabled = LibrariesDefault()
	prgrm.ProgramLibrariesEnabled[opcodetable.LibraryCodeFile] = true
	source := "package main\nimport \"sys/os\"\nfunc main() {\n\tprintf(\"create %d\\n\", os.Create(\"a.txt\"))\n\tprintf(\"open %d\\n\", os.Open(\"a.txt\"))\n\tprintf(\"directory [%s]\\n\", os.GetWorkingDirectory())\n}\n"
	if errorLines, err := ProgramCompile(prgrm, []ast.CXSourceFilePathText{"file-system-missing.cx"}, []string{source}); err != nil {
		t.Fatalf("%v %q", err, errorLines)
	}
	if code, printed := embeddingOldLoopRun(t, prgrm); code != 0 || printed != "create -1\nopen -1\ndirectory []\n" {
		t.Errorf("code %d, printed %q", code, printed)
	}
}
