package packagetree

import (
	"testing"

	sourceargs "github.com/skycoin/skycoin-cx/t0-cx-compiler-sourceargs"
	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t0-cx-runtime-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader"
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

func TestAddDependenciesCycle(t *testing.T) {
	importMap := map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText{"a": {"b"}, "b": {"a"}}
	got := DependenciesRecursiveAdd(importMap, []syspackages.PackageImportPathText{"a"}, 0, map[int]bool{})
	want := ImportTreeText("`--a\n   `--b\n      `--a (import cycle)\n")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
