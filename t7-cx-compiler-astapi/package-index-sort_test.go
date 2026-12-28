package astapi_test

import (
	"slices"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t6-cx-library-registry"
	"github.com/skycoin/skycoin-cx/t7-cx-compiler-astapi"
)

func TestFunctionalPackagesKeepTheOrderTheyWereAdded(t *testing.T) {
	cxprogram := registry.ProgramMake()
	want := []ast.CXNameText{"main", "second", "third", "fourth", "fifth", "sixth"}
	for _, packageName := range want {
		if err := astapi.EmptyPackageAdd(cxprogram, packageName); err != nil {
			t.Fatal(err)
		}
	}
	for _, packageName := range want[1:] {
		if err := astapi.PackageEmptyFunctionAdd(cxprogram, packageName, "Shared"); err != nil {
			t.Fatal(err)
		}
	}
	list := astapi.PackagesNameListGet(cxprogram)
	if got := list[len(list)-len(want):]; !slices.Equal(got, want) {
		t.Errorf("packages %v, want %v", got, want)
	}
	second, err := astapi.PackageFind(cxprogram, "second")
	if err != nil {
		t.Fatal(err)
	}
	for range 20 {
		function, err := astapi.FunctionFind(cxprogram, "Shared")
		if err != nil {
			t.Fatal(err)
		}
		if function.Package != ast.CXPackageIndex(second.Index) {
			t.Fatalf("FunctionFind took package %d, want %d", function.Package, second.Index)
		}
	}
}
