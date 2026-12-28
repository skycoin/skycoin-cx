package packagetree

import (
	"testing"

	sourceargs "github.com/skycoin/skycoin-cx/t0-cx-compiler-sourceargs"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader"
)

func TestFunctionalTree(t *testing.T) {
	const want = "main\n|--sys/os\n|--testimport2\n|  |--testimport1\n|  |  `--sys/gl\n|  `--testimport3\n|     `--testimport1\n|        `--sys/gl\n`--testimport1\n   `--sys/gl\n"
	_, _, sourceCodes, perr := sourceargs.Parse([]string{"test_tree"}, true, hostpath.SourceFileNew)
	if perr != nil {
		t.Fatal(perr)
	}
	if err := packageloader.CXProgramLoad("TestTree", sourceCodes); err != nil {
		t.Fatal(err)
	}
	output, err := ImportTreeGet("TestTree")
	if err != nil {
		t.Fatal(err)
	}
	if output != want {
		t.Errorf("GetImportTree:\n got %q\nwant %q", output, want)
	}
}
