package packagegraph

import (
	"testing"

	sourceargs "github.com/skycoin/skycoin-cx/t0-cx-compiler-sourceargs"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader"
)

func TestFunctionalGraph(t *testing.T) {
	const want = "id=0, module=main, imports=4,1,2,\nid=1, module=testimport2, imports=2,3,\nid=2, module=testimport1, imports=5,\nid=3, module=testimport3, imports=2,\nid=4, module=sys/os, imports=,\nid=5, module=sys/gl, imports=,\n"
	_, _, sourceCodes, perr := sourceargs.Parse([]string{"test_tree"}, true, hostpath.SourceFileNew)
	if perr != nil {
		t.Fatal(perr)
	}
	if err := packageloader.CXProgramLoad("TestTree", sourceCodes); err != nil {
		t.Fatal(err)
	}
	output, err := ImportGraphGet("TestTree")
	if err != nil {
		t.Fatal(err)
	}
	if output != want {
		t.Errorf("GetImportGraph:\n got %q\nwant %q", output, want)
	}
}
