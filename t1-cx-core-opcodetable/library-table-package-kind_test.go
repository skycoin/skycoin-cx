package opcodetable

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
)

// TestFunctionalLibraryTablePackageClassified fails when a library of LibraryTable is
// not named by exactly one row of syspackages.PackageClassTable, or a row
// names a library that does not exist.
func TestFunctionalLibraryTablePackageClassified(t *testing.T) {
	rows := map[syspackages.PackageLibraryName]int{}
	for _, class := range syspackages.PackageClassTable {
		for _, name := range class.PackageClassLibraryNames {
			if _, found := LibraryByName(name); !found {
				t.Errorf("package %s names the unknown library %s", class.PackageClassName, name)
			}
			rows[name]++
		}
	}
	for _, library := range LibraryTable {
		// The random opcodes are type functions such as i32.rand, of no package.
		if library.LibraryCode == LibraryCodeRandom {
			continue
		}
		if rows[library.LibraryName] != 1 {
			t.Errorf("library %s is named by %d rows of PackageClassTable, want 1", library.LibraryName, rows[library.LibraryName])
		}
	}
}
