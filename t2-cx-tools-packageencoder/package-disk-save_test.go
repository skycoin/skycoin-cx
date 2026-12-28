package packageencoder

import (
	"os"
	"path/filepath"
	"testing"

	sourceargs "github.com/skycoin/skycoin-cx/t0-cx-compiler-sourceargs"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader"
)

func TestFunctionalSavePackage(t *testing.T) {
	_, _, sourceCodes, perr := sourceargs.Parse([]string{"test_tree"}, true, hostpath.SourceFileNew)
	if perr != nil {
		t.Fatal(perr)
	}
	if err := packageloader.CXProgramLoad("Test", sourceCodes); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "out") + "/"
	outputDirectory, err := hostpath.OutputDirectoryNew(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := PackagesToDiskSave("Test", outputDirectory); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "src", "testimport2", "testimport2file.cx"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("test_tree", "src", "testimport2", "testimport2file.cx"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("saved file differs from the source:\n got %q\nwant %q", got, want)
	}
}
