package programgenerator_test

import (
	"bytes"
	"reflect"
	"sort"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t9-cx-compiler-astapi"
)

// sampleProgramWithPackages is the sample program plus packages that each
// declare functions, so the serializer has several packages to order.
func sampleProgramWithPackages(t *testing.T) *ast.CXProgram {
	t.Helper()
	prgrm := generateSampleProgramFromCXEvolves(t, false)
	for _, pkg := range []ast.CXNameText{"alpha", "beta", "gamma", "delta"} {
		// OBJMODEL: state.CXPackageMng.CXPackageAlloc(), phase 4 #361.
		// Now an arena insert, site S0050.
		if err := astapi.EmptyPackageAdd(prgrm, pkg); err != nil {
			t.Fatal(err)
		}
		for _, fn := range []ast.CXNameText{"one", "two", "three"} {
			if err := astapi.PackageEmptyFunctionAdd(prgrm, pkg, pkg+"_"+fn); err != nil {
				t.Fatal(err)
			}
		}
	}
	return prgrm
}

// packageFunctions returns the function names of each package.
func packageFunctions(prgrm *ast.CXProgram) map[string][]string {
	got := map[string][]string{}
	for name, pkgIdx := range prgrm.Packages {
		// OBJMODEL: state.CXPackageMng.CXPackageGet(gid), phase 5 #362.
		// Now an arena getter, site S0052.
		pkg, err := prgrm.PackageFromArrayGet(pkgIdx)
		if err != nil {
			continue
		}
		fns := []string{}
		for fnName := range pkg.Functions {
			fns = append(fns, string(prgrm.CXProgramNameText(fnName)))
		}
		sort.Strings(fns)
		got[string(prgrm.CXProgramNameText(name))] = fns
	}
	return got
}

func TestFunctionalSerializeIsDeterministic(t *testing.T) {
	prgrm := sampleProgramWithPackages(t)
	first, err := ast.CXProgramSerialize(prgrm, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		again, err := ast.CXProgramSerialize(prgrm, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, again) {
			diff := 0
			for j := range first {
				if j < len(again) && first[j] != again[j] {
					diff++
				}
			}
			t.Fatalf("serialization %d differs from the first in %d of %d bytes", i+2, diff, len(first))
		}
	}
}

func TestFunctionalSerializeKeepsFunctionsInTheirPackage(t *testing.T) {
	prgrm := sampleProgramWithPackages(t)
	want := packageFunctions(prgrm)
	for i := 0; i < 10; i++ {
		b, err := ast.CXProgramSerialize(prgrm, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		// OBJMODEL: state.CXProgramMng.CXProgramAlloc(), phase 4 #371.
		// Now a constructor call, site S0053.
		got, err := ast.Deserialize(b, nil)
		if err != nil {
			t.Fatal(err)
		}
		if gotFns := packageFunctions(got); !reflect.DeepEqual(gotFns, want) {
			t.Fatalf("round trip %d moved functions between packages:\n got %v\nwant %v", i+1, gotFns, want)
		}
	}
}
